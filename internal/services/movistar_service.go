package services

import (
    "bytes"
    "context"
    "encoding/json"
    "errors"
    "fmt"
    "net/http"
    "time"
)

// MovistarRequest models the JSON body provided by the user.
type MovistarRequest struct {
    VisitID        string `json:"visitId"`
    ContentURL     string `json:"contentUrl"`
    ContentType    string `json:"contentType"`
    ContentID      string `json:"contentId"`
    TemplateID     string `json:"templateId"`
    SourceID       string `json:"sourceId"`
    CampaignID     string `json:"campaignId"`
    ThankyouPage   string `json:"thankyouPageUrl"`
    FormID         string `json:"formId"`
    ButtonID       string `json:"buttonId"`
    ContactData    map[string]interface{} `json:"contactData"`
    ContactFiles   []interface{}          `json:"contactFiles"`
}

type MovistarService struct {
    apiURL string
    client *http.Client
}

// NewMovistarService returns a configured MovistarService.
func NewMovistarService(apiURL string) *MovistarService {
    return &MovistarService{
        apiURL: apiURL,
        client: &http.Client{Timeout: 15 * time.Second},
    }
}

// SendC2C posts the payload to the Movistar endpoint with headers similar to a browser request.
func (s *MovistarService) SendC2C(ctx context.Context, payload MovistarRequest) (int, string, string, error) {
    data, err := json.Marshal(payload)
    if err != nil {
        return 0, "", "", err
    }

    req, err := http.NewRequestWithContext(ctx, "POST", s.apiURL, bytes.NewBuffer(data))
    if err != nil {
        return 0, "", "", err
    }

    // Set headers from the provided example. Cookie is optional and may be large; it's included if present in apiURL config usage.
    req.Header.Set("Content-Type", "application/json")
    req.Header.Set("Accept", "application/json, text/javascript, */*; q=0.01")
    req.Header.Set("X-Requested-With", "XMLHttpRequest")
    req.Header.Set("Origin", "https://movistar-promociones.pe")
    req.Header.Set("Referer", "https://movistar-promociones.pe/s/portabilidad?keyword=Movistar%20Portabilidad")
    req.Header.Set("User-Agent", "Go-Client")
    req.Header.Set("Accept-Language", "en-GB,en;q=0.9")

    resp, err := s.client.Do(req)
    if err != nil {
        return 0, "", "", err
    }
    defer resp.Body.Close()

    // Parse response body to extract data.status
    var parsed struct {
        Status      interface{} `json:"status"`
        Description string      `json:"description"`
        Data        map[string]interface{} `json:"data"`
    }

    if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
        // If we can't parse the body, still return status code and a parsing error
        if resp.StatusCode != http.StatusOK {
            return resp.StatusCode, "", "", errors.New("failed to send movistar c2c: " + resp.Status)
        }
        return resp.StatusCode, "Enviado a Movistar correctamente ;)", "", fmt.Errorf("failed to parse movistar response body: %w", err)
    }

    // get data.status as string if present
    var dataStatus string
    if parsed.Data != nil {
        if v, ok := parsed.Data["status"]; ok && v != nil {
            switch t := v.(type) {
            case string:
                dataStatus = t
            default:
                dataStatus = fmt.Sprintf("%v", t)
            }
        }
    }

    if resp.StatusCode != http.StatusOK {
        return resp.StatusCode, "", dataStatus, errors.New("failed to send movistar c2c: " + resp.Status)
    }

    return resp.StatusCode, "Enviado a Movistar correctamente ;)", dataStatus, nil
}
