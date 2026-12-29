package cli

func init() {
	messages[LangEN]["err.config_unreadable"] = "The settings file %s could not be read, so the command was not run. Repair or remove it and try again."
	messages[LangES]["err.config_unreadable"] = "No se pudo leer el archivo de configuración %s, así que no se ejecutó el comando. Repáralo o elimínalo y vuelve a intentarlo."
	messages[LangEN]["err.state_unreadable"] = "The sync history file %s could not be read, so the command was not run. Repair or remove it and try again."
	messages[LangES]["err.state_unreadable"] = "No se pudo leer el historial de sincronización %s, así que no se ejecutó el comando. Repáralo o elimínalo y vuelve a intentarlo."
	messages[LangEN]["err.unreadable_copy"] = "A copy was kept at %s."
	messages[LangES]["err.unreadable_copy"] = "Se guardó una copia en %s."
	messages[LangEN]["label.failed"] = "Failed"
	messages[LangES]["label.failed"] = "Con error"
}
