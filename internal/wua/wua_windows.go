//go:build windows

package wua

import (
	"errors"
	"fmt"
	"os"
	"runtime"
	"time"

	ole "github.com/go-ole/go-ole"
	"github.com/go-ole/go-ole/oleutil"
	"golang.org/x/sys/windows"
)

// clientAppID shows up in WindowsUpdate.log, so admins can tell our calls
// apart from the built-in Windows Update client.
const clientAppID = "FERMAN"

// Probe runs one read-only search and collects reboot and service state.
//
// The search is synchronous and may take minutes on a server that has not
// been scanned recently. COM calls cannot be cancelled from Go; callers that
// need a deadline should run Probe in a goroutine and exit the process.
func Probe(opts Options) (*Report, error) {
	// COM state belongs to an OS thread, so keep this goroutine on one.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	if err := ole.CoInitializeEx(0, ole.COINIT_APARTMENTTHREADED); err != nil {
		var oe *ole.OleError
		// S_FALSE (1): COM was already initialized on this thread.
		if !errors.As(err, &oe) || oe.Code() != 1 {
			return nil, fmt.Errorf("wua: CoInitializeEx: %w", err)
		}
	}
	defer ole.CoUninitialize()

	r := &Report{
		ProbeStarted: time.Now().UTC(),
		Criteria:     opts.criteria(),
		Online:       !opts.Offline,
		OSVersion:    osVersion(),
	}
	r.Hostname, _ = os.Hostname()

	reboot, err := rebootRequired()
	if err != nil {
		r.Warnings = append(r.Warnings, "reboot state: "+err.Error())
	}
	r.RebootRequired = reboot

	r.Services, err = services(r)
	if err != nil {
		r.Warnings = append(r.Warnings, "update services: "+err.Error())
	}

	if err := search(r); err != nil {
		return r, err
	}
	return r, nil
}

func osVersion() string {
	v := windows.RtlGetVersion()
	return fmt.Sprintf("%d.%d.%d", v.MajorVersion, v.MinorVersion, v.BuildNumber)
}

// createObject instantiates a WUA automation object by ProgID.
func createObject(progID string) (*ole.IDispatch, error) {
	unk, err := oleutil.CreateObject(progID)
	if err != nil {
		return nil, comErr("create "+progID, err)
	}
	defer unk.Release()
	disp, err := unk.QueryInterface(ole.IID_IDispatch)
	if err != nil {
		return nil, comErr("query IDispatch on "+progID, err)
	}
	return disp, nil
}

func rebootRequired() (bool, error) {
	si, err := createObject("Microsoft.Update.SystemInfo")
	if err != nil {
		return false, err
	}
	defer si.Release()
	return propBool(si, "RebootRequired")
}

func services(r *Report) ([]Service, error) {
	sm, err := createObject("Microsoft.Update.ServiceManager")
	if err != nil {
		return nil, err
	}
	defer sm.Release()

	coll, err := propDispatch(sm, "Services")
	if err != nil {
		return nil, err
	}
	defer coll.Release()

	var out []Service
	err = forEach(coll, func(svc *ole.IDispatch) error {
		var s Service
		var err error
		if s.Name, err = propString(svc, "Name"); err != nil {
			return err
		}
		if s.ServiceID, err = propString(svc, "ServiceID"); err != nil {
			return err
		}
		if s.IsManaged, err = propBool(svc, "IsManaged"); err != nil {
			return err
		}
		// IUpdateService2; absent on very old agents.
		if s.IsDefaultAU, err = propBool(svc, "IsDefaultAUService"); err != nil {
			r.Warnings = append(r.Warnings, "IsDefaultAUService: "+err.Error())
		}
		out = append(out, s)
		return nil
	})
	return out, err
}

func search(r *Report) error {
	session, err := createObject("Microsoft.Update.Session")
	if err != nil {
		return err
	}
	defer session.Release()

	if _, err := oleutil.PutProperty(session, "ClientApplicationID", clientAppID); err != nil {
		r.Warnings = append(r.Warnings, "ClientApplicationID: "+err.Error())
	}

	sv, err := oleutil.CallMethod(session, "CreateUpdateSearcher")
	if err != nil {
		return comErr("CreateUpdateSearcher", err)
	}
	searcher := sv.ToIDispatch()
	if searcher == nil {
		return errors.New("wua: CreateUpdateSearcher returned no object")
	}
	defer searcher.Release()

	if _, err := oleutil.PutProperty(searcher, "Online", r.Online); err != nil {
		return comErr("set Online", err)
	}
	// ServerSelection stays at ssDefault, so WSUS policy is respected.

	start := time.Now()
	rv, err := oleutil.CallMethod(searcher, "Search", r.Criteria)
	r.SearchDuration = time.Since(start)
	if err != nil {
		return comErr("Search", err)
	}
	result := rv.ToIDispatch()
	if result == nil {
		return errors.New("wua: Search returned no result object")
	}
	defer result.Release()

	code, err := propInt(result, "ResultCode")
	if err != nil {
		return err
	}
	r.ResultCode = ResultCode(code)

	updates, err := propDispatch(result, "Updates")
	if err != nil {
		return err
	}
	defer updates.Release()

	return forEach(updates, func(u *ole.IDispatch) error {
		upd, err := readUpdate(u, r)
		if err != nil {
			return err
		}
		r.Updates = append(r.Updates, upd)
		return nil
	})
}

func readUpdate(u *ole.IDispatch, r *Report) (Update, error) {
	var out Update
	var err error
	if out.Title, err = propString(u, "Title"); err != nil {
		return out, err
	}
	// MsrcSeverity is empty (VT_NULL or "") for unrated updates.
	out.MsrcSeverity, _ = propString(u, "MsrcSeverity")
	if out.IsDownloaded, err = propBool(u, "IsDownloaded"); err != nil {
		return out, err
	}
	if out.IsMandatory, err = propBool(u, "IsMandatory"); err != nil {
		return out, err
	}
	// IUpdate3.BrowseOnly: true for optional updates.
	if out.BrowseOnly, err = propBool(u, "BrowseOnly"); err != nil {
		r.Warnings = append(r.Warnings, "BrowseOnly: "+err.Error())
	}
	if t, err := propTime(u, "LastDeploymentChangeTime"); err == nil {
		out.LastChanged = t
	}

	if id, err := propDispatch(u, "Identity"); err == nil {
		out.UpdateID, _ = propString(id, "UpdateID")
		out.Revision, _ = propInt(id, "RevisionNumber")
		id.Release()
	} else {
		return out, err
	}

	if ib, err := propDispatch(u, "InstallationBehavior"); err == nil {
		rb, _ := propInt(ib, "RebootBehavior")
		out.RebootBehavior = RebootBehavior(rb)
		out.CanRequestUser, _ = propBool(ib, "CanRequestUserInput")
		ib.Release()
	} else {
		return out, err
	}

	if kbs, err := propDispatch(u, "KBArticleIDs"); err == nil {
		out.KBs, err = stringCollection(kbs)
		kbs.Release()
		if err != nil {
			return out, err
		}
	} else {
		return out, err
	}

	if cats, err := propDispatch(u, "Categories"); err == nil {
		err = forEach(cats, func(c *ole.IDispatch) error {
			name, err := propString(c, "Name")
			if err == nil {
				out.Categories = append(out.Categories, name)
			}
			return err
		})
		cats.Release()
		if err != nil {
			return out, err
		}
	} else {
		return out, err
	}
	return out, nil
}

// forEach calls fn for every object in a WUA collection (Count/Item).
func forEach(coll *ole.IDispatch, fn func(*ole.IDispatch) error) error {
	n, err := propInt(coll, "Count")
	if err != nil {
		return err
	}
	for i := 0; i < n; i++ {
		item, err := propDispatch(coll, "Item", i)
		if err != nil {
			return err
		}
		err = fn(item)
		item.Release()
		if err != nil {
			return err
		}
	}
	return nil
}

func stringCollection(coll *ole.IDispatch) ([]string, error) {
	n, err := propInt(coll, "Count")
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, n)
	for i := 0; i < n; i++ {
		s, err := propString(coll, "Item", i)
		if err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, nil
}

// getValue reads a property and converts it to a Go value, freeing the VARIANT.
func getValue(d *ole.IDispatch, name string, params ...interface{}) (interface{}, error) {
	v, err := oleutil.GetProperty(d, name, params...)
	if err != nil {
		return nil, comErr("get "+name, err)
	}
	defer v.Clear()
	return v.Value(), nil
}

// propDispatch returns an object-valued property. The caller releases it.
func propDispatch(d *ole.IDispatch, name string, params ...interface{}) (*ole.IDispatch, error) {
	v, err := oleutil.GetProperty(d, name, params...)
	if err != nil {
		return nil, comErr("get "+name, err)
	}
	disp := v.ToIDispatch()
	if disp == nil {
		v.Clear()
		return nil, fmt.Errorf("wua: %s is not an object (VT %d)", name, v.VT)
	}
	return disp, nil // ownership passes to the caller; no Clear
}

func propString(d *ole.IDispatch, name string, params ...interface{}) (string, error) {
	val, err := getValue(d, name, params...)
	if err != nil {
		return "", err
	}
	switch s := val.(type) {
	case string:
		return s, nil
	case nil:
		return "", nil
	}
	return "", fmt.Errorf("wua: %s is %T, want string", name, val)
}

func propBool(d *ole.IDispatch, name string) (bool, error) {
	val, err := getValue(d, name)
	if err != nil {
		return false, err
	}
	b, ok := val.(bool)
	if !ok {
		return false, fmt.Errorf("wua: %s is %T, want bool", name, val)
	}
	return b, nil
}

func propInt(d *ole.IDispatch, name string) (int, error) {
	val, err := getValue(d, name)
	if err != nil {
		return 0, err
	}
	switch n := val.(type) {
	case int8:
		return int(n), nil
	case int16:
		return int(n), nil
	case int32:
		return int(n), nil
	case int64:
		return int(n), nil
	case uint8:
		return int(n), nil
	case uint16:
		return int(n), nil
	case uint32:
		return int(n), nil
	}
	return 0, fmt.Errorf("wua: %s is %T, want integer", name, val)
}

func propTime(d *ole.IDispatch, name string) (time.Time, error) {
	val, err := getValue(d, name)
	if err != nil {
		return time.Time{}, err
	}
	t, ok := val.(time.Time)
	if !ok {
		return time.Time{}, fmt.Errorf("wua: %s is %T, want time", name, val)
	}
	return t.UTC(), nil
}

// comErr wraps a COM failure with the HRESULT that WUA documents (for example
// 0x8024402C for a proxy or DNS problem). For exceptions raised through
// IDispatch the useful code is the SCODE inside EXCEPINFO.
func comErr(op string, err error) error {
	var oe *ole.OleError
	if errors.As(err, &oe) {
		code := uint32(oe.Code())
		if ei, ok := oe.SubError().(ole.EXCEPINFO); ok && ei.SCODE() != 0 {
			code = ei.SCODE()
		}
		return fmt.Errorf("wua: %s: HRESULT 0x%08X: %w", op, code, err)
	}
	return fmt.Errorf("wua: %s: %w", op, err)
}
