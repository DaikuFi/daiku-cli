// Package i18n contains the deliberately small human-language surface of the
// CLI. Machine-readable output, command names, flags, and error codes must not
// pass through this package.
package i18n

import (
	"fmt"
	"strings"
)

type Language string

const (
	English Language = "en"
	Spanish Language = "es"
)

type Key string

const (
	RootDescription Key = "root.description"
	UsageHeading    Key = "help.usage"
	CommandsHeading Key = "help.commands"
	ExamplesHeading Key = "help.examples"
	FlagsHeading    Key = "help.flags"
	ErrorPrefix     Key = "error.prefix"
	NoResults       Key = "output.no_results"
	ConfirmPrompt   Key = "prompt.confirm"
	ConfirmHint     Key = "prompt.confirm_hint"
	AmbiguousPrompt Key = "prompt.ambiguous"
	AmbiguousHint   Key = "prompt.ambiguous_hint"
	InvalidChoice   Key = "prompt.invalid_choice"
	Aborted         Key = "prompt.aborted"
)

var messages = map[Language]map[Key]string{
	English: {
		RootDescription: "Manage Daiku from the command line",
		UsageHeading:    "Usage",
		CommandsHeading: "Commands",
		ExamplesHeading: "Examples",
		FlagsHeading:    "Flags",
		ErrorPrefix:     "Error",
		NoResults:       "No results.",
		ConfirmPrompt:   "%s Continue?",
		ConfirmHint:     "Type %s to confirm",
		AmbiguousPrompt: "Multiple matches found. Choose one:",
		AmbiguousHint:   "Enter a number (1-%d)",
		InvalidChoice:   "Invalid choice.",
		Aborted:         "Cancelled.",
	},
	Spanish: {
		RootDescription: "Gestiona Daiku desde la línea de comandos",
		UsageHeading:    "Uso",
		CommandsHeading: "Comandos",
		ExamplesHeading: "Ejemplos",
		FlagsHeading:    "Opciones",
		ErrorPrefix:     "Error",
		NoResults:       "No hay resultados.",
		ConfirmPrompt:   "%s ¿Continuar?",
		ConfirmHint:     "Escribe %s para confirmar",
		AmbiguousPrompt: "Se encontraron varias coincidencias. Elige una:",
		AmbiguousHint:   "Ingresa un número (1-%d)",
		InvalidChoice:   "Opción inválida.",
		Aborted:         "Cancelado.",
	},
}

var humanSpanish = map[string]string{
	"Manage Daiku from the command line":                         "Gestiona Daiku desde la línea de comandos",
	"Help about any command":                                     "Ayuda sobre cualquier comando",
	"Help provides help for any command in the application.":     "Muestra ayuda sobre cualquier comando de la aplicación.",
	"Print the Daiku CLI version":                                "Muestra la versión del CLI de Daiku",
	"Manage named Daiku profiles":                                "Gestiona perfiles de Daiku",
	"Add a profile":                                              "Agrega un perfil",
	"Select the active profile":                                  "Selecciona el perfil activo",
	"List profiles":                                              "Lista los perfiles",
	"Remove a profile and its local credentials":                 "Elimina un perfil y sus credenciales locales",
	"Authenticate with Daiku":                                    "Autentícate con Daiku",
	"Sign in using OAuth":                                        "Inicia sesión con OAuth",
	"Revoke and remove credentials":                              "Revoca y elimina las credenciales",
	"Show authentication status":                                 "Muestra el estado de autenticación",
	"Generate the autocompletion script for the specified shell": "Genera el script de autocompletado para el shell indicado",
	"List machine-readable command metadata":                     "Lista metadatos de comandos para máquinas",
	"write a stable JSON envelope":                               "escribe un envelope JSON estable",
	"enable agent-safe JSON output and disable input":            "habilita salida JSON segura para agentes y desactiva la entrada",
	"disable all interactive input":                              "desactiva toda entrada interactiva",
	"human output language: en or es":                            "idioma de salida humana: en o es",
	"Daiku API URL":                                              "URL de la API de Daiku",
	"remove local credentials without revoking the token":        "elimina credenciales locales sin revocar el token",
	"skip the interactive confirmation":                          "omite la confirmación interactiva",
	"Added profile %s.\n":                                        "Perfil %s agregado.\n",
	"Using profile %s.\n":                                        "Usando el perfil %s.\n",
	"Removed profile %s.\n":                                      "Perfil %s eliminado.\n",
	"Logged in as profile %s.\n":                                 "Sesión iniciada con el perfil %s.\n",
	"Logged out profile %s.\n":                                   "Sesión cerrada para el perfil %s.\n",
	"Profile %s is logged in.\n":                                 "El perfil %s tiene una sesión activa.\n",
	"Profile %s is not logged in.\n":                             "El perfil %s no tiene una sesión activa.\n",
	"Open this URL to continue authentication:\n%s\n":            "Abre esta URL para continuar la autenticación:\n%s\n",
	"Remove profile %s.":                                         "Eliminar el perfil %s.",
	"Log out profile %s.":                                        "Cerrar la sesión del perfil %s.",
	"profile already exists":                                     "el perfil ya existe",
	"profile does not exist":                                     "el perfil no existe",
	"log out this profile before removing it":                    "cierra la sesión de este perfil antes de eliminarlo",
	"profile configuration could not be updated":                 "no se pudo actualizar la configuración de perfiles",
	"profile configuration could not be read":                    "no se pudo leer la configuración de perfiles",
	"select a profile before authenticating":                     "selecciona un perfil antes de autenticarte",
	"credentials could not be stored securely":                   "no se pudieron guardar las credenciales de forma segura",
	"credentials could not be read securely":                     "no se pudieron leer las credenciales de forma segura",
	"local credentials could not be removed":                     "no se pudieron eliminar las credenciales locales",
	"credentials could not be revoked; use --local-only to remove only the local copy": "no se pudieron revocar las credenciales; usa --local-only para eliminar sólo la copia local",
	"confirmation requires an interactive terminal; pass --yes to continue":            "la confirmación requiere una terminal interactiva; usa --yes para continuar",
	"operation cancelled":            "operación cancelada",
	"confirmation could not be read": "no se pudo leer la confirmación",
	"profile name must contain only letters, numbers, '.', '_' or '-'": "el nombre del perfil sólo puede contener letras, números, '.', '_' o '-'",
	"invalid API URL":                          "URL de API inválida",
	"API URL must be an absolute /api/v1/ URL": "la URL de API debe ser una URL absoluta que termine en /api/v1/",
	"API URL must use HTTPS":                   "la URL de API debe usar HTTPS",
	"NAME":                                     "NOMBRE",
	"API URL":                                  "URL DE API",
	"CURRENT":                                  "ACTUAL",
	"yes":                                      "sí",
	"no":                                       "no",
	"Manage households":                        "Gestiona hogares",
	"List households":                          "Lista los hogares",
	"Get a household":                          "Muestra un hogar",
	"Create a household":                       "Crea un hogar",
	"Update a household":                       "Actualiza un hogar",
	"Set household mode":                       "Configura el modo del hogar",
	"Delete a household":                       "Elimina un hogar",
	"Reorder households":                       "Reordena los hogares",
	"Manage account groups":                    "Gestiona grupos de cuentas",
	"List account groups":                      "Lista los grupos de cuentas",
	"Create account group":                     "Crea un grupo de cuentas",
	"Update account group":                     "Actualiza un grupo de cuentas",
	"Delete account group":                     "Elimina un grupo de cuentas",
	"Reorder account groups":                   "Reordena los grupos de cuentas",
	"Manage accounts":                          "Gestiona cuentas",
	"List accounts":                            "Lista las cuentas",
	"Create an account":                        "Crea una cuenta",
	"Update an account":                        "Actualiza una cuenta",
	"Archive an account":                       "Archiva una cuenta",
	"Unarchive an account":                     "Desarchiva una cuenta",
	"Adjust an account balance":                "Ajusta el saldo de una cuenta",
	"Reorder accounts":                         "Reordena las cuentas",
	"Manage categories":                        "Gestiona categorías",
	"List categories":                          "Lista las categorías",
	"Create category":                          "Crea una categoría",
	"Update category":                          "Actualiza una categoría",
	"Delete category":                          "Elimina una categoría",
	"Reorder categories":                       "Reordena las categorías",
	"Manage tags":                              "Gestiona etiquetas",
	"List tags":                                "Lista las etiquetas",
	"Create tag":                               "Crea una etiqueta",
	"Update tag":                               "Actualiza una etiqueta",
	"Delete tag":                               "Elimina una etiqueta",
	"Manage institutions":                      "Gestiona instituciones",
	"List institutions":                        "Lista las instituciones",
	"Create institution":                       "Crea una institución",
	"Update institution":                       "Actualiza una institución",
	"Delete institution":                       "Elimina una institución",
	"household ID":                             "ID del hogar",
	"household name":                           "nombre del hogar",
	"display currency":                         "moneda de visualización",
	"household emoji":                          "emoji del hogar",
	"account mode (required)":                  "modo de cuentas (obligatorio)",
	"resource IDs in desired order":            "IDs de recursos en el orden deseado",
	"household IDs in desired order":           "IDs de hogares en el orden deseado",
	"account name":                             "nombre de la cuenta",
	"account type":                             "tipo de cuenta",
	"account group ID":                         "ID del grupo de cuentas",
	"institution ID":                           "ID de la institución",
	"opening balance":                          "saldo inicial",
	"target balance":                           "saldo objetivo",
	"adjustment date":                          "fecha del ajuste",
	"adjustment note":                          "nota del ajuste",
	"Delete household %s.":                     "Eliminar el hogar %s.",
	"Delete resource %s.":                      "Eliminar el recurso %s.",
	"Archive account %s.":                      "Archivar la cuenta %s.",
	"Adjust account %s balance.":               "Ajustar el saldo de la cuenta %s.",
	"clear the parent category":                "quita la categoría padre",
	"clear the account group":                  "quita el grupo de la cuenta",
	"clear the institution":                    "quita la institución",
	"name":                                     "nombre",
	"emoji":                                    "emoji",
	"color":                                    "color",
	"domain":                                   "dominio",
	"country":                                  "país",
	"currency":                                 "moneda",
	"ISO country code":                         "código ISO del país",
	"account number":                           "número de cuenta",
	"account holder":                           "titular de la cuenta",
	"make this the default account":            "establece esta cuenta como predeterminada",
	"Inspect budget summaries and manage budget rules":    "Consulta resúmenes y gestiona reglas de presupuesto",
	"Show a monthly budget summary":                       "Muestra un resumen mensual del presupuesto",
	"Show planned budgets for a year":                     "Muestra los presupuestos planificados para un año",
	"Show budget suggestions for a month":                 "Muestra sugerencias de presupuesto para un mes",
	"Manage category budget rules":                        "Gestiona reglas de presupuesto por categoría",
	"List category budget rules":                          "Lista las reglas de presupuesto por categoría",
	"Create a category budget rule":                       "Crea una regla de presupuesto por categoría",
	"Update a category budget rule":                       "Actualiza una regla de presupuesto por categoría",
	"Delete a category budget rule":                       "Elimina una regla de presupuesto por categoría",
	"Manage recurring templates and their occurrences":    "Gestiona plantillas recurrentes y sus ocurrencias",
	"List recurring templates":                            "Lista las plantillas recurrentes",
	"Create a recurring template":                         "Crea una plantilla recurrente",
	"Update a recurring template":                         "Actualiza una plantilla recurrente",
	"Delete a recurring template":                         "Elimina una plantilla recurrente",
	"List and resolve server-generated occurrences":       "Lista y resuelve ocurrencias generadas por el servidor",
	"List recurring occurrences":                          "Lista las ocurrencias recurrentes",
	"Confirm an occurrence as a human entry":              "Confirma una ocurrencia como entrada humana",
	"Skip a pending occurrence":                           "Omite una ocurrencia pendiente",
	"Snooze a pending occurrence":                         "Pospone una ocurrencia pendiente",
	"calendar year":                                       "año calendario",
	"month (1-12)":                                        "mes (1-12)",
	"category ID":                                         "ID de categoría",
	"budget amount":                                       "monto del presupuesto",
	"scope: monthly, yearly or month":                     "alcance: monthly, yearly o month",
	"pinned year (required for month scope)":              "año fijado (obligatorio para alcance month)",
	"clear the pinned month":                              "elimina el mes fijado",
	"clear the pinned year":                               "elimina el año fijado",
	"ISO currency published by the API contract":          "moneda ISO publicada por el contrato de API",
	"frequency: monthly or yearly":                        "frecuencia: monthly o yearly",
	"transaction type: expense, income or transfer":       "tipo de movimiento: expense, income o transfer",
	"creation mode: auto or confirm":                      "modo de creación: auto o confirm",
	"source account ID":                                   "ID de cuenta de origen",
	"destination account ID for transfers":                "ID de cuenta de destino para transferencias",
	"start date (YYYY-MM-DD)":                             "fecha de inicio (AAAA-MM-DD)",
	"day of month (1-31)":                                 "día del mes (1-31)",
	"month of year for yearly templates (1-12)":           "mes del año para plantillas anuales (1-12)",
	"whether the template is active":                      "si la plantilla está activa",
	"clear the source account":                            "elimina la cuenta de origen",
	"clear the destination account":                       "elimina la cuenta de destino",
	"clear the category":                                  "elimina la categoría",
	"clear the month of year":                             "elimina el mes del año",
	"occurrence status":                                   "estado de la ocurrencia",
	"final date (YYYY-MM-DD)":                             "fecha final (AAAA-MM-DD)",
	"final amount":                                        "monto final",
	"final destination amount for transfers":              "monto final de destino para transferencias",
	"reminder date (YYYY-MM-DD)":                          "fecha del recordatorio (AAAA-MM-DD)",
	"Budget summary for %02d/%d (%s).\n":                  "Resumen del presupuesto para %02d/%d (%s).\n",
	"Planned budgets for %d (%s).\n":                      "Presupuestos planificados para %d (%s).\n",
	"Budget suggestions for %02d/%d (%s).\n":              "Sugerencias de presupuesto para %02d/%d (%s).\n",
	"%d budget rules.\n":                                  "%d reglas de presupuesto.\n",
	"Budget rule created.\n":                              "Regla de presupuesto creada.\n",
	"Budget rule updated.\n":                              "Regla de presupuesto actualizada.\n",
	"Budget rule deleted.\n":                              "Regla de presupuesto eliminada.\n",
	"Delete budget rule %s.":                              "Eliminar la regla de presupuesto %s.",
	"%d recurring templates.\n":                           "%d plantillas recurrentes.\n",
	"Recurring template created.\n":                       "Plantilla recurrente creada.\n",
	"Recurring template updated.\n":                       "Plantilla recurrente actualizada.\n",
	"Recurring template deleted.\n":                       "Plantilla recurrente eliminada.\n",
	"Delete recurring template %s.":                       "Eliminar la plantilla recurrente %s.",
	"%d recurring occurrences.\n":                         "%d ocurrencias recurrentes.\n",
	"Recurring occurrence confirmed.\n":                   "Ocurrencia recurrente confirmada.\n",
	"Recurring occurrence skipped.\n":                     "Ocurrencia recurrente omitida.\n",
	"Recurring occurrence snoozed.\n":                     "Ocurrencia recurrente pospuesta.\n",
	"Confirm recurring occurrence %s.":                    "Confirmar la ocurrencia recurrente %s.",
	"Skip recurring occurrence %s.":                       "Omitir la ocurrencia recurrente %s.",
	"currency is not supported by the Daiku API contract": "la moneda no está publicada por el contrato de API de Daiku",
	"provide at least one field to update":                "indica al menos un campo para actualizar",
	"a field cannot be set and cleared together":          "un campo no se puede establecer y eliminar a la vez",
	"your role does not allow this operation":             "tu rol no permite esta operación",
	"the occurrence is already resolved":                  "la ocurrencia ya está resuelta",
	"description":                                         "descripción",
	"amount":                                              "monto",
	"month (required for month scope)":                    "mes (obligatorio para alcance month)",
	"month must be between 1 and 12":                      "el mes debe estar entre 1 y 12",
	"year must be provided and greater than zero":         "debes indicar un año mayor que cero",
	"category, amount, currency and scope are required":   "categoría, monto, moneda y alcance son obligatorios",
	"scope must be monthly, yearly or month":              "el alcance debe ser monthly, yearly o month",
	"month scope requires --month 1-12 and --year":        "el alcance month requiere --month 1-12 y --year",
	"month and year are only valid for month scope":       "mes y año solo son válidos para el alcance month",
	"description, amount, currency, frequency, type, creation-mode and day are required": "descripción, monto, moneda, frecuencia, tipo, modo de creación y día son obligatorios",
	"frequency must be monthly or yearly":                                                "la frecuencia debe ser monthly o yearly",
	"type must be expense, income or transfer":                                           "el tipo debe ser expense, income o transfer",
	"creation-mode must be auto or confirm":                                              "el modo de creación debe ser auto o confirm",
	"day must be between 1 and 31":                                                       "el día debe estar entre 1 y 31",
	"yearly frequency requires --month":                                                  "la frecuencia yearly requiere --month",
	"month is only valid for yearly frequency":                                           "el mes solo es válido para la frecuencia yearly",
	"transfer templates require --account and --destination-account":                     "las plantillas de transferencia requieren --account y --destination-account",
	"destination-account is only valid for transfers":                                    "destination-account solo es válido para transferencias",
	"status must be all, pending, confirmed, skipped or superseded":                      "el estado debe ser all, pending, confirmed, skipped o superseded",
	"amount is required":                                                                 "el monto es obligatorio",
	"date must use YYYY-MM-DD":                                                           "la fecha debe usar AAAA-MM-DD",
	"authentication is required":                                                         "se requiere autenticación",
	"the requested resource was not found":                                               "no se encontró el recurso solicitado",
	"the Daiku API request failed":                                                       "falló la solicitud a la API de Daiku",
	"the Daiku API returned an invalid budget response":                                  "la API de Daiku devolvió una respuesta de presupuesto inválida",
	"the Daiku API could not be reached":                                                 "no se pudo conectar con la API de Daiku",
	"the Daiku API response could not be read":                                           "no se pudo leer la respuesta de la API de Daiku",
	"select and authenticate a profile first":                                            "selecciona y autentica un perfil primero",
	"the active profile is not authenticated":                                            "el perfil activo no está autenticado",
	"Manage portfolios and inspect server-calculated totals":                             "Gestiona portafolios y consulta totales calculados por el servidor",
	"List portfolios":                                                                    "Lista portafolios",
	"Get a portfolio":                                                                    "Muestra un portafolio",
	"Create a portfolio":                                                                 "Crea un portafolio",
	"Update a portfolio":                                                                 "Actualiza un portafolio",
	"Delete a portfolio":                                                                 "Elimina un portafolio",
	"Show server-calculated assets, liabilities and net worth":                           "Muestra activos, pasivos y patrimonio calculados por el servidor",
	"Show server-calculated portfolio holdings":                                          "Muestra las tenencias calculadas por el servidor",
	"Manage portfolio buckets":                                                           "Gestiona grupos del portafolio",
	"List buckets":                                                                       "Lista grupos",
	"Create a bucket":                                                                    "Crea un grupo",
	"Update a bucket":                                                                    "Actualiza un grupo",
	"Delete a bucket":                                                                    "Elimina un grupo",
	"Manage assets, cashflows and value history":                                         "Gestiona activos, flujos de caja e historial de valor",
	"List assets":                                                                        "Lista activos",
	"Create an asset":                                                                    "Crea un activo",
	"Update an asset":                                                                    "Actualiza un activo",
	"Delete an asset":                                                                    "Elimina un activo",
	"Manage asset cashflows":                                                             "Gestiona flujos de caja del activo",
	"List cashflows, including transaction links":                                        "Lista flujos de caja, incluidos sus vínculos a transacciones",
	"Create a cashflow":                                                                  "Crea un flujo de caja",
	"Update a cashflow":                                                                  "Actualiza un flujo de caja",
	"Delete a cashflow":                                                                  "Elimina un flujo de caja",
	"Manage asset value history":                                                         "Gestiona el historial de valor del activo",
	"List value history":                                                                 "Lista el historial de valor",
	"Create a value-history point":                                                       "Crea un punto del historial de valor",
	"Update a value-history point":                                                       "Actualiza un punto del historial de valor",
	"Delete a value-history point":                                                       "Elimina un punto del historial de valor",
	"portfolio name":                                                                     "nombre del portafolio",
	"portfolio emoji":                                                                    "emoji del portafolio",
	"portfolio ID":                                                                       "ID del portafolio",
	"portfolio ID (omit for user-wide aggregate)":                                        "ID del portafolio (omitir para el agregado del usuario)",
	"portfolio must not be empty":                                                        "el ID del portafolio no puede estar vacío",
	"make this the default portfolio":                                                    "lo establece como portafolio predeterminado",
	"bucket name":                                                                        "nombre del grupo",
	"bucket type":                                                                        "tipo de grupo",
	"bucket emoji":                                                                       "emoji del grupo",
	"bucket ID":                                                                          "ID del grupo",
	"sort order":                                                                         "orden",
	"asset name":                                                                         "nombre del activo",
	"asset type":                                                                         "tipo de activo",
	"asset ID":                                                                           "ID del activo",
	"current value (sent verbatim to Daiku)":                                             "valor actual (enviado sin cambios a Daiku)",
	"quantity":                                                                           "cantidad",
	"price per unit":                                                                     "precio por unidad",
	"ticker symbol":                                                                      "símbolo bursátil",
	"notes":                                                                              "notas",
	"mark as liability":                                                                  "lo marca como pasivo",
	"exclude from projections":                                                           "lo excluye de las proyecciones",
	"date (YYYY-MM-DD)":                                                                  "fecha (AAAA-MM-DD)",
	"cash in amount":                                                                     "monto de entrada",
	"cash out amount":                                                                    "monto de salida",
	"cash in currency":                                                                   "moneda de entrada",
	"cash out currency":                                                                  "moneda de salida",
	"recorded value":                                                                     "valor registrado",
	"recorded quantity":                                                                  "cantidad registrada",
	"ISO currency supported by Daiku":                                                    "moneda ISO admitida por Daiku",
	"last price update (RFC3339)":                                                        "última actualización de precio (RFC3339)",
	"clear quantity":                                                                     "borra la cantidad",
	"clear price per unit":                                                               "borra el precio por unidad",
	"clear ticker symbol":                                                                "borra el símbolo bursátil",
	"clear last price update":                                                            "borra la última actualización de precio",
	"clear cash in amount":                                                               "borra el monto de entrada",
	"clear cash out amount":                                                              "borra el monto de salida",
	"clear cash in currency":                                                             "borra la moneda de entrada",
	"clear cash out currency":                                                            "borra la moneda de salida",
	"clear recorded quantity":                                                            "borra la cantidad registrada",
	"select a profile before using portfolios":                                           "selecciona un perfil antes de usar portafolios",
	"authenticate the active profile before using portfolios":                            "autentica el perfil activo antes de usar portafolios",
	"the active profile has an invalid API URL":                                          "el perfil activo tiene una URL de API inválida",
	"the Daiku API client could not be created":                                          "no se pudo crear el cliente de la API de Daiku",
	"the request body could not be encoded":                                              "no se pudo codificar el cuerpo de la solicitud",
	"unsupported currency":                                                               "moneda no admitida",
	"invalid asset type":                                                                 "tipo de activo inválido",
	"last-price-update must use RFC3339":                                                 "last-price-update debe usar RFC3339",
	"invalid bucket type":                                                                "tipo de grupo inválido",
	"type must be cash, investments, crypto, real_estate, vehicles or other": "el tipo debe ser cash, investments, crypto, real_estate, vehicles u other",
	"Manage projection scenarios and rules":                                  "Gestiona escenarios y reglas de proyección",
	"Manage projection scenarios":                                            "Gestiona escenarios de proyección",
	"List projection scenarios":                                              "Lista escenarios de proyección",
	"Create a projection scenario":                                           "Crea un escenario de proyección",
	"Update a projection scenario":                                           "Actualiza un escenario de proyección",
	"Delete a projection scenario":                                           "Elimina un escenario de proyección",
	"Manage projection rules":                                                "Gestiona reglas de proyección",
	"List projection rules":                                                  "Lista reglas de proyección",
	"Create a projection rule":                                               "Crea una regla de proyección",
	"Update a projection rule":                                               "Actualiza una regla de proyección",
	"Delete a projection rule":                                               "Elimina una regla de proyección",
	"Calculate a projection on the server":                                   "Calcula una proyección en el servidor",
	"Calculate retirement readiness on the server":                           "Calcula la preparación para el retiro en el servidor",
	"Inspect server-calculated portfolio reports":                            "Consulta reportes de portafolio calculados por el servidor",
	"Show the server-calculated net worth series":                            "Muestra la serie de patrimonio calculada por el servidor",
	"Show server-calculated currency exposure":                               "Muestra la exposición por moneda calculada por el servidor",
	"List server-resolved exchange rates":                                    "Lista cotizaciones resueltas por el servidor",
	"scenario ID":                                                            "ID del escenario",
	"scenario name":                                                          "nombre del escenario",
	"display color":                                                          "color de visualización",
	"birth year":                                                             "año de nacimiento",
	"display order":                                                          "orden de visualización",
	"make scenario active":                                                   "marca el escenario como activo",
	"asset, debt, income or expense":                                         "activo, deuda, ingreso o gasto",
	"server rule type":                                                       "tipo de regla del servidor",
	"JSON object with the server rule configuration":                         "objeto JSON con la configuración de la regla del servidor",
	"enable rule":                                                            "activa la regla",
	"requested date (YYYY-MM-DD; server resolves prior business day)":        "fecha solicitada (AAAA-MM-DD; el servidor resuelve el día hábil anterior)",
	"Projection scenario created.\n":                                         "Escenario de proyección creado.\n",
	"Projection scenario updated.\n":                                         "Escenario de proyección actualizado.\n",
	"Projection scenario deleted.\n":                                         "Escenario de proyección eliminado.\n",
	"Projection rule created.\n":                                             "Regla de proyección creada.\n",
	"Projection rule updated.\n":                                             "Regla de proyección actualizada.\n",
	"Projection rule deleted.\n":                                             "Regla de proyección eliminada.\n",
	"Delete projection scenario %s.":                                         "Eliminar el escenario de proyección %s.",
	"Delete projection rule %s.":                                             "Eliminar la regla de proyección %s.",
	"DATE":                                                                   "FECHA",
	"NET WORTH":                                                              "PATRIMONIO",
	"ASSETS":                                                                 "ACTIVOS",
	"LIABILITIES":                                                            "PASIVOS",
	"CURRENCY":                                                               "MONEDA",
	"NATIVE":                                                                 "NATIVO",
	"CONVERTED":                                                              "CONVERTIDO",
	"PERCENT":                                                                "PORCENTAJE",
	"AS OF":                                                                  "AL",
	"FROM":                                                                   "ORIGEN",
	"TO":                                                                     "DESTINO",
	"RATE":                                                                   "COTIZACIÓN",
	"ID":                                                                     "ID",
	"CATEGORY":                                                               "CATEGORÍA",
	"TYPE":                                                                   "TIPO",
	"clear the birth year":                                                   "borra el año de nacimiento",
	"name must not be empty":                                                 "el nombre no puede estar vacío",
	"birth year is invalid":                                                  "el año de nacimiento no es válido",
	"birth-year and clear-birth-year cannot be used together": "birth-year y clear-birth-year no pueden usarse juntos",
	"config is required":                                           "config es obligatorio",
	"config must be a valid JSON object":                           "config debe ser un objeto JSON válido",
	"config must contain exactly one JSON object":                  "config debe contener exactamente un objeto JSON",
	"config currency is not allowed by the API contract":           "la moneda de config no está permitida por el contrato de la API",
	"config frequency is not allowed by the API contract":          "la frecuencia de config no está permitida por el contrato de la API",
	"config target_bucket_type is not allowed by the API contract": "el target_bucket_type de config no está permitido por el contrato de la API",
	"category must be asset, debt, income or expense":              "category debe ser asset, debt, income o expense",
	"type must not be empty":                                       "type no puede estar vacío",
	"the request was rejected by the server":                       "el servidor rechazó la solicitud",
	"the requested portfolio or scenario was not found":            "no se encontró el portafolio o escenario solicitado",

	"Find matching transactions for a cashflow before linking or creating one":                                                                         "Busca movimientos compatibles antes de vincular o crear uno",
	"Link a transaction to a cashflow. Check candidates first. Use --expense-id or create with --household and --description":                          "Vincula un movimiento al flujo de caja. Revisá los candidatos y usá --expense-id o creá uno con --household y --description",
	"Replace a cashflow link and keep the previous transaction. Check candidates first. Use --expense-id or create with --household and --description": "Reemplaza el vínculo y conserva el movimiento anterior. Revisá los candidatos y usá --expense-id o creá uno con --household y --description",
	"Unlink a cashflow side and preserve both records and the account balance":                                                                         "Desvincula un lado del flujo de caja y conserva ambos registros y el saldo",
	"--side must be cash_in or cash_out":                             "--side debe ser cash_in o cash_out",
	"asset and cashflow IDs are required":                            "se requieren los identificadores del activo y del flujo de caja",
	"use a nonempty --expense-id without --account or --description": "usá un --expense-id válido sin --account ni --description",
	"provide --expense-id or both --household and --description":     "indicá --expense-id o los dos parámetros --household y --description",
	"--account requires an account ID":                               "--account requiere el identificador de la cuenta",
}

var householdSpanish = map[string]string{
	"Select the household for the active profile":                          "Selecciona el hogar para el perfil activo",
	"Show the household selected for the active profile":                   "Muestra el hogar seleccionado para el perfil activo",
	"Clear the household selected for the active profile":                  "Quita el hogar seleccionado para el perfil activo",
	"household ID (defaults to the selected household)":                    "ID del hogar (usa el hogar seleccionado de forma predeterminada)",
	"Using household %s (%s) for profile %s.\n":                            "Usando el hogar %s (%s) para el perfil %s.\n",
	"Cleared the selected household for profile %s.\n":                     "Se quitó el hogar seleccionado del perfil %s.\n",
	"pass --household or select one with daiku households use <household>": "usa --household o selecciona uno con daiku households use <household>",
}

var transactionSpanish = map[string]string{
	"Manage transactions":                  "Gestiona transacciones",
	"Manage transfers":                     "Gestiona transferencias",
	"Manage installment plans":             "Gestiona planes de cuotas",
	"List transactions":                    "Lista transacciones",
	"Search transactions":                  "Busca transacciones",
	"Get a transaction":                    "Muestra una transacción",
	"Create a transaction":                 "Crea una transacción",
	"Update a transaction":                 "Actualiza una transacción",
	"Delete a transaction":                 "Elimina una transacción",
	"Create transactions in bulk":          "Crea transacciones en lote",
	"Update matching transactions in bulk": "Actualiza transacciones en lote",
	"Preview all transactions to delete and return their selection fingerprint": "Previsualiza los movimientos y devuelve la huella de la selección",
	"Delete the exact set returned by transactions preview-delete":              "Elimina la selección de transactions preview-delete",
	"confirm the previewed deletion":                                            "confirmar la eliminación previsualizada",
	"fingerprint returned by transactions preview-delete":                       "huella devuelta por transactions preview-delete",
	"Delete all transactions":                                                   "Elimina todas las transacciones",
	"Create a balanced transfer":                                                "Crea una transferencia balanceada",
	"Convert a transaction to a transfer":                                       "Convierte una transacción en transferencia",
	"List transfer candidates":                                                  "Lista candidatos para una transferencia",
	"Unlink both transfer legs":                                                 "Desvincula ambas partes de una transferencia",
	"Create an installment plan":                                                "Crea un plan de cuotas",
	"List installment plans":                                                    "Lista planes de cuotas",
	"Show an installment plan":                                                  "Muestra un plan de cuotas",
	"Update an installment plan":                                                "Actualiza un plan de cuotas",
	"household ID":                                                              "ID del hogar",
	"search query":                                                              "texto de búsqueda",
	"inclusive start date":                                                      "fecha inicial inclusiva",
	"inclusive end date":                                                        "fecha final inclusiva",
	"month 1-12":                                                                "mes 1-12",
	"four-digit year":                                                           "año de cuatro dígitos",
	"transaction currency code":                                                 "código de moneda de la transacción",
	"page number (starts at 1)":                                                 "número de página (comienza en 1)",
	"results per page (1-200)":                                                  "resultados por página (1-200)",
	"fetch every matching transaction without pagination":                       "obtiene todas las transacciones coincidentes sin paginación",
	"account ID":                                                                "ID de la cuenta",
	"category ID":                                                               "ID de la categoría",
	"recurring or one-time":                                                     "recurrente o única",
	"expense or income":                                                         "gasto o ingreso",
	"newest, oldest, amount_high, or amount_low":                                "newest, oldest, amount_high o amount_low",
	"tag ID (repeatable)":                                                       "ID de etiqueta (repetible)",
	"decimal amount":                                                            "importe decimal",
	"description":                                                               "descripción",
	"amount posted to the selected account":                                     "importe registrado en la cuenta seleccionada",
	"currency code published by the transaction API contract":                   "código de moneda publicado por el contrato de transacciones",
	"transaction date (YYYY-MM-DD)":                                             "fecha de la transacción (AAAA-MM-DD)",
	"recurring expense ID":                                                      "ID de la transacción recurrente",
	"expense, income, transfer, or adjustment":                                  "gasto, ingreso, transferencia o ajuste",
	"set account to null":                                                       "establece la cuenta en null",
	"set account_amount to null":                                                "establece account_amount en null",
	"set category to null":                                                      "establece la categoría en null",
	"set recurring_expense to null":                                             "establece recurring_expense en null",
	"replace tag_ids with an empty list":                                        "reemplaza tag_ids por una lista vacía",
	"this, future, or plan for installments":                                    "this, future o plan para cuotas",
	"JSON file, or - for stdin":                                                 "archivo JSON, o - para stdin",
	"source account ID":                                                         "ID de la cuenta de origen",
	"destination account ID":                                                    "ID de la cuenta de destino",
	"source decimal amount":                                                     "importe decimal de origen",
	"destination decimal amount":                                                "importe decimal de destino",
	"transfer date":                                                             "fecha de la transferencia",
	"existing peer transaction ID":                                              "ID de la transacción contraparte existente",
	"peer decimal amount":                                                       "importe decimal de la contraparte",
	"purchase total as decimal string":                                          "total de la compra como importe decimal",
	"currency code published by the installment API contract":                   "código de moneda publicado por el contrato de cuotas",
	"purchase date":                                                             "fecha de compra",
	"number of installments":                                                    "cantidad de cuotas",
	"purchase total, never cuota amount":                                        "total de la compra, nunca el importe de una cuota",
	"UYU, USD, or EUR":                                                          "UYU, USD o EUR",
	"transaction service is not configured":                                     "el servicio de transacciones no está configurado",
	"date must use YYYY-MM-DD":                                                  "la fecha debe usar AAAA-MM-DD",
	"amount must be a positive decimal string with at most two fractional digits":      "el importe debe ser un decimal positivo con hasta dos dígitos fraccionarios",
	"amount must be a decimal string with at most ten whole and two fractional digits": "el importe debe ser un decimal con hasta diez dígitos enteros y dos fraccionarios",
	"currency is not supported by the transaction API contract":                        "la moneda no está admitida por el contrato de transacciones",
	"currency is not supported by the installment API contract":                        "la moneda no está admitida por el contrato de cuotas",
	"select a profile before using transactions":                                       "selecciona un perfil antes de usar transacciones",
	"authentication manager is not configured":                                         "el gestor de autenticación no está configurado",
	"authenticate this profile before using transactions":                              "autentica este perfil antes de usar transacciones",
	"profile configuration contains an invalid API URL":                                "la configuración del perfil contiene una URL de API inválida",
	"the Daiku API client could not be created":                                        "no se pudo crear el cliente de la API de Daiku",
	"the Daiku API returned an invalid transaction list":                               "la API de Daiku devolvió una lista de transacciones inválida",
	"the Daiku API returned an invalid installment response":                           "la API de Daiku devolvió una respuesta de cuotas inválida",
	"the Daiku API installment response could not be read":                             "no se pudo leer la respuesta de cuotas de la API de Daiku",
	"transaction update could not be encoded":                                          "no se pudo codificar la actualización de la transacción",
	"bulk update could not be encoded":                                                 "no se pudo codificar la actualización en lote",
	"installment update could not be encoded":                                          "no se pudo codificar la actualización del plan de cuotas",
	"--query is required":                                                              "--query es obligatorio",
	"--from must not be after --to":                                                    "--from no puede ser posterior a --to",
	"--all cannot be combined with --page or --page-size":                              "--all no puede combinarse con --page ni --page-size",
	"page must be greater than zero":                                                   "la página debe ser mayor que cero",
	"page-size must be between 1 and 200":                                              "page-size debe estar entre 1 y 200",
	"month must be between 1 and 12":                                                   "el mes debe estar entre 1 y 12",
	"year must be between 1 and 9999":                                                  "el año debe estar entre 1 y 9999",
	"kind must be recurring or one-time":                                               "kind debe ser recurring o one-time",
	"type must be expense or income":                                                   "type debe ser expense o income",
	"type must be expense, income, or transfer":                                        "type debe ser expense, income o transfer",
	"invalid ordering":                                                                 "orden inválido",
	"a value flag cannot be combined with its clear flag":                              "una opción con valor no puede combinarse con su opción para limpiar",
	"invalid transaction type":                                                         "tipo de transacción inválido",
	"at least one update flag is required":                                             "se requiere al menos una opción de actualización",
	"scope must be this, future, or plan":                                              "scope debe ser this, future o plan",
	"input file could not be opened":                                                   "no se pudo abrir el archivo de entrada",
	"input must be valid JSON matching the API contract":                               "la entrada debe ser JSON válido y coincidir con el contrato de la API",
	"input must contain exactly one JSON value":                                        "la entrada debe contener exactamente un valor JSON",
	"expenses must not be empty":                                                       "expenses no puede estar vacío",
	"ids and updates are required":                                                     "ids y updates son obligatorios",
	"source and destination accounts must differ":                                      "las cuentas de origen y destino deben ser distintas",
	"exactly one of --to-account or --peer is required":                                "se requiere exactamente una de --to-account o --peer",
	"count must be between 2 and 60":                                                   "count debe estar entre 2 y 60",
	"amount must be at least 0.01 per installment":                                     "el importe debe ser al menos 0,01 por cuota",
	"Showing %d of %d transactions. Use --all to fetch every matching transaction.\n":  "Mostrando %d de %d transacciones. Usa --all para obtener todas las transacciones coincidentes.\n",

	"expense, income, or transfer (omit to include adjustments)": "gasto, ingreso o transferencia (omitir para incluir ajustes)",
}

// Parse accepts only the two product languages. Empty means auto-detect.
func Parse(value string) (Language, error) {
	value = strings.ToLower(strings.TrimSpace(value))
	if value == "" {
		return "", nil
	}
	value = strings.SplitN(strings.ReplaceAll(value, "_", "-"), "-", 2)[0]
	switch Language(value) {
	case English, Spanish:
		return Language(value), nil
	default:
		return "", fmt.Errorf("unsupported language %q (use en or es)", value)
	}
}

// Resolve uses the explicit flag first, then the first present locale variable.
// A configured but unsupported value is an error instead of silently consulting
// a lower-priority variable, which keeps locale selection predictable.
func Resolve(explicit string, lookup func(string) (string, bool)) (Language, error) {
	if language, err := Parse(explicit); err != nil || language != "" {
		return language, err
	}
	for _, name := range []string{"DAIKU_LANG", "LC_ALL", "LC_MESSAGES", "LANG"} {
		value, ok := lookup(name)
		if !ok {
			continue
		}
		locale := strings.TrimSpace(strings.SplitN(value, ".", 2)[0])
		if strings.EqualFold(locale, "C") || strings.EqualFold(locale, "POSIX") {
			return English, nil
		}
		language, err := Parse(locale)
		if err != nil || language == "" {
			return "", fmt.Errorf("unsupported locale in %s: %q (use en or es)", name, value)
		}
		return language, nil
	}
	return English, nil
}

type Localizer struct{ Language Language }

func New(language Language) Localizer {
	if language != Spanish {
		language = English
	}
	return Localizer{Language: language}
}

func (l Localizer) Text(key Key, args ...any) string {
	message, ok := messages[l.Language][key]
	if !ok {
		message = messages[English][key]
	}
	return fmt.Sprintf(message, args...)
}

// Human translates prose only. Identifiers embedded in Cobra Use strings are
// intentionally left untouched so commands and flags remain English.
func (l Localizer) Human(value string) string {
	if l.Language == Spanish {
		switch value {
		case "Read authentication status. Exit code 0 means the status was read successfully, including when logged_in is false. Scripts should inspect data.logged_in from --json output.":
			return "Lee el estado de autenticación. El código de salida 0 indica que el estado se leyó correctamente, incluso cuando logged_in es false. Los scripts deben consultar data.logged_in en la salida de --json."
		case "Create transactions from one JSON object with an expenses array. Pass a path to --file, or pass --file - to read the same JSON from stdin.":
			return "Crea transacciones desde un objeto JSON con un array expenses. Pasa una ruta a --file, o usa --file - para leer el mismo JSON desde stdin."
		case "Update transactions from one JSON object with ids and updates. updates accepts account and category; use null to clear either field. Pass a path to --file, or pass --file - to read the same JSON from stdin.":
			return "Actualiza transacciones desde un objeto JSON con ids y updates. updates acepta account y category; usa null para borrar cualquiera de los campos. Pasa una ruta a --file, o usa --file - para leer el mismo JSON desde stdin."
		case "Inspect available projection rule types":
			return "Consulta los tipos de reglas de proyección disponibles"
		case "List available projection rule types":
			return "Lista los tipos de reglas de proyección disponibles"
		case "Get a projection rule type":
			return "Muestra un tipo de regla de proyección"
		case "the requested projection rule type was not found":
			return "no se encontró el tipo de regla de proyección solicitado"
		case "server rule type; inspect with daiku projections rule-types list":
			return "tipo de regla del servidor; consúltalos con daiku projections rule-types list"
		case "JSON object using config_fields from daiku projections rule-types get <type>":
			return "objeto JSON que usa config_fields de daiku projections rule-types get <type>"
		case "PRIORITY":
			return "PRIORIDAD"
		case "FIELD":
			return "CAMPO"
		case "FIELD TYPE":
			return "TIPO DE CAMPO"
		case "REQUIRED":
			return "OBLIGATORIO"
		case "PLACEHOLDER":
			return "PLACEHOLDER"
		case "LABEL KEY":
			return "CLAVE DE ETIQUETA"
		}
		if strings.HasPrefix(value, "help for ") {
			return "ayuda de " + strings.TrimPrefix(value, "help for ")
		}
		if rest, ok := strings.CutPrefix(value, "asset type: "); ok {
			return "tipo de activo: " + rest
		}
		if rest, ok := strings.CutPrefix(value, "account type: "); ok {
			return "tipo de cuenta: " + rest
		}
		if rest, ok := strings.CutPrefix(value, "bucket type: "); ok {
			return "tipo de grupo: " + rest
		}
		if rest, ok := strings.CutPrefix(value, "invalid asset type; accepted values: "); ok {
			return "tipo de activo inválido; valores aceptados: " + rest
		}
		if rest, ok := strings.CutPrefix(value, "invalid account type; accepted values: "); ok {
			return "tipo de cuenta inválido; valores aceptados: " + rest
		}
		if rest, ok := strings.CutPrefix(value, "invalid bucket type; accepted values: "); ok {
			return "tipo de grupo inválido; valores aceptados: " + rest
		}
		if rest, ok := strings.CutPrefix(value, "version for "); ok {
			return "versión de " + rest
		}
		if strings.HasPrefix(value, "cannot set and clear ") {
			field := strings.TrimSuffix(strings.TrimPrefix(value, "cannot set and clear "), " together")
			translated := map[string]string{"quantity": "cantidad", "price-per-unit": "precio por unidad", "ticker": "símbolo bursátil", "last-price-update": "última actualización de precio", "cash-in": "entrada", "cash-out": "salida", "cash-in-currency": "moneda de entrada", "cash-out-currency": "moneda de salida"}
			if localized, ok := translated[field]; ok {
				field = localized
			}
			return "no se puede establecer y borrar " + field + " a la vez"
		}
		if strings.HasPrefix(value, "Daiku API returned HTTP ") {
			return "La API de Daiku respondió HTTP " + strings.TrimPrefix(value, "Daiku API returned HTTP ")
		}
		if translated, ok := humanSpanish[value]; ok {
			return translated
		}
		if translated, ok := householdSpanish[value]; ok {
			return translated
		}
		if translated, ok := transactionSpanish[value]; ok {
			return translated
		}
	}
	return value
}

func (l Localizer) Humanf(format string, args ...any) string {
	return fmt.Sprintf(l.Human(format), args...)
}
