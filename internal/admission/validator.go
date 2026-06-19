package admission

// --- NOS STRUCTURES DE DONNÉES (Le calque de notre JSON) ---

// AdmissionReview représente le format global envoyé par K8s
type AdmissionReview struct {
	Request  *AdmissionRequest  `json:"request,omitempty"`
	Response *AdmissionResponse `json:"response,omitempty"`
}

// AdmissionRequest contient les détails de la requête de K8s
type AdmissionRequest struct {
	UID    string `json:"uid"`
	Object Object `json:"object"`
}

// Object simule la structure simplifiée d'un Pod (conteneur) K8s
type Object struct {
	Metadata Metadata `json:"metadata"`
	Spec     Spec     `json:"spec"`
}

type Metadata struct {
	Name string `json:"name"`
}

type Spec struct {
	Containers []Container `json:"containers"`
}

type Container struct {
	Name            string          `json:"name"`
	Image           string          `json:"image"`
	SecurityContext SecurityContext `json:"securityContext"`
}

type SecurityContext struct {
	Privileged bool `json:"privileged"`
}

// AdmissionResponse est le verdict que notre code va renvoyer
type AdmissionResponse struct {
	UID     string  `json:"uid"`
	Allowed bool    `json:"allowed"`
	Status  *Status `json:"status,omitempty"`
}

type Status struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// --- LA LOGIQUE CYBER ---

// ValidatePod examine le Pod et décide s'il est sécurisé ou non
func ValidatePod(request *AdmissionRequest) *AdmissionResponse {
	response := &AdmissionResponse{
		UID:     request.UID,
		Allowed: true, // Par défaut, on accepte
	}

	// On passe en revue tous les conteneurs du Pod
	for _, container := range request.Object.Spec.Containers {
		// REGLE CYBER : Si un seul conteneur est "privileged", on bloque tout !
		if container.SecurityContext.Privileged {
			response.Allowed = false
			response.Status = &Status{
				Code:    403,
				Message: "ALERTE CYBER : Le conteneur '" + container.Name + "' demande des privilèges root (Privileged: true). Déploiement refusé pour des raisons de sécurité Cloud.",
			}
			return response
		}
	}

	return response
}
