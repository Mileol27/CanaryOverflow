package main

import (
	"context"
	"flag"
	"fmt"
	"log"

	"CanaryOverflow/internal/services"
)

func main() {
	// Define command-line flags
	phone := flag.String("phone", "", "Número de teléfono")
	name := flag.String("name", "", "Nombre del usuario")
	email := flag.String("email", "", "Correo electrónico del usuario")

	// Parse the flags
	flag.Parse()

	// Validate required flags
	if *phone == "" || *name == "" || *email == "" {
		log.Fatalf("Error: Debes proporcionar el número de teléfono, nombre y correo electrónico usando los flags --phone, --name y --email")
	}

	apiURL := "https://claro-middleware-apigw-brjb7ubo.uk.gateway.dev/api/frontoffice/vtex/createPreOrderCatologo"

	payload := services.ClaroRequest{
		Persona: struct {
			FormNombre              string `json:"formNombre"`
			NumeroDocumento         string `json:"numeroDocumento"`
			Telefono                string `json:"telefono"`
			TipoDocumento           string `json:"tipoDocumento"`
			Email                   string `json:"email"`
			FlagTerminosCondiciones string `json:"flagTerminosCondiciones"`
			FlagProteccionDatos     string `json:"flagProteccionDatos"`
		}{
			FormNombre:              *name,
			NumeroDocumento:         "65777335",
			Telefono:                *phone,
			TipoDocumento:           "dni",
			Email:                   *email,
			FlagTerminosCondiciones: "Si",
			FlagProteccionDatos:     "Si",
		},
	}

	response, err := services.SubscribeToClaro(apiURL, payload)
	if err != nil {
		log.Fatalf("Error: %v", err)
	}

	fmt.Println(response)

	// --- Send to Movistar using the same phone value ---
	movistarAPI := "https://movistar-promociones.pe/public/c2c/process"
	movistarSvc := services.NewMovistarService(movistarAPI)

	movPayload := services.MovistarRequest{
		VisitID:      "d01eaf0b-1d52-4855-b4a1-024cd542644e",
		ContentURL:   "https://movistar-promociones.pe/s/portabilidad?keyword=Movistar%20Portabilidad",
		ContentType:  "Website",
		ContentID:    "MS_MV3_M_Portabilidad",
		TemplateID:   "Movistar-10-03-2020",
		SourceID:     "portabilidad",
		CampaignID:   "MS_MV3_M_Portabilidad",
		ThankyouPage: "https://movistar-promociones.pe/t/s/portabilidad/c2c",
		FormID:       "formulario-1",
		ButtonID:     "formulario-1_0",
		ContactData: map[string]interface{}{
			"phone": *phone,
		},
		ContactFiles: []interface{}{},
	}

	movStatus, movResp, movDataStatus, err := movistarSvc.SendC2C(context.Background(), movPayload)
	if err != nil {
		log.Fatalf("Movistar error: %v", err)
	}
	fmt.Printf("Movistar response (status=%d): %s\n", movStatus, movResp)
	if movDataStatus != "" {
		fmt.Printf("Movistar data.status: %s\n", movDataStatus)
	}
}
