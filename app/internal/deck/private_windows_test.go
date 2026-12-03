package deck

import (
	"fmt"
	"unsafe"

	"golang.org/x/sys/windows"
)

// ownerOnlyHolds says why path is not private on Windows (0.19.6 D-120), as
// platform/private's own test reads it: its
// DACL must be protected, inheriting nothing, and hold one entry, allowing the
// user the test runs as.
func ownerOnlyHolds(path string) error {
	sd, err := windows.GetNamedSecurityInfo(path, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION)
	if err != nil {
		return err
	}
	ctl, _, err := sd.Control()
	if err != nil {
		return err
	}
	if ctl&windows.SE_DACL_PROTECTED == 0 {
		return fmt.Errorf("%s inherits its folder's DACL", path)
	}
	dacl, _, err := sd.DACL()
	if err != nil || dacl == nil {
		return fmt.Errorf("%s has no DACL, which allows everyone: %v", path, err)
	}
	if dacl.AceCount != 1 {
		return fmt.Errorf("%s's DACL holds %d entries; want the user's alone", path, dacl.AceCount)
	}
	var ace *windows.ACCESS_ALLOWED_ACE
	if err := windows.GetAce(dacl, 0, &ace); err != nil {
		return err
	}
	u, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return err
	}
	sid := (*windows.SID)(unsafe.Pointer(&ace.SidStart))
	if ace.Header.AceType != windows.ACCESS_ALLOWED_ACE_TYPE || !sid.Equals(u.User.Sid) {
		return fmt.Errorf("%s's one entry is type %d for %s; want an allow for %s", path, ace.Header.AceType, sid, u.User.Sid)
	}
	return nil
}
