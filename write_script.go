package zabbix

// Omitted references preserve access on update. The zero ID removes the
// corresponding restriction. Only host and event scripts can restrict users.
func validateScriptPermissions[G, U ~string](scope, kind, access *int, group *G, users *U, params []ScriptParameterInput) error {
	if scope != nil && *scope != 1 && *scope != 2 && *scope != 4 {
		return ValidationError("script scope must be action, host or event")
	}
	if scope != nil && *scope == 1 && (kind != nil && *kind == 6 || users != nil && *users != "0") {
		return ValidationError("action scripts cannot open URLs or restrict user groups")
	}
	if kind != nil && (*kind < 0 || *kind > 6 || *kind == 4) {
		return ValidationError("unsupported script type")
	}
	if access != nil && *access != int(PermissionRead) && *access != int(PermissionReadWrite) {
		return ValidationError("invalid script host permission")
	}
	if err := validateDefaultRef(group, "groupid"); err != nil {
		return err
	}
	if err := validateDefaultRef(users, "usrgrpid"); err != nil {
		return err
	}
	if kind != nil && *kind != 5 && len(params) > 0 {
		return ValidationError("only webhook scripts support parameters")
	}
	names := make(map[string]bool, len(params))
	for _, param := range params {
		if err := param.validate(); err != nil {
			return err
		}
		if param.Value == nil || names[param.Name] {
			return ValidationError("script parameters require unique names and explicit values")
		}
		names[param.Name] = true
	}
	return nil
}
