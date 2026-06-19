package admission

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
)

// HandleAdmissionRéceptionne la requête HTTP de K8s
func HandleAdmission(w http.ResponseWriter, r *http.Request) {
	// 1. Sécurité de base : On accepte uniquement les requêtes POST
	if r.Method != http.MethodPost {
		http.Error(w, "Méthode non autorisée", http.StatusMethodNotAllowed)
		return
	}

	// 2. Lecture du corps (body) de la requête JSON
	body, err := io.ReadAll(r.Body)
	if err != nil {
		log.Printf("Erreur lors de la lecture du body: %v", err)
		http.Error(w, "Impossible de lire la requête", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	// 3. Transformation du JSON en structures Go (Unmarshal)
	var admissionReviewRequested AdmissionReview
	if err := json.Unmarshal(body, &admissionReviewRequested); err != nil {
		log.Printf("Erreur de décodage JSON: %v", err)
		http.Error(w, "JSON invalide", http.StatusBadRequest)
		return
	}

	// Vérification de sécurité : s'assurer qu'il y a bien une requête à analyser
	if admissionReviewRequested.Request == nil {
		http.Error(w, "Requête d'admission vide", http.StatusBadRequest)
		return
	}

	// 4. Appel de notre logique Cyber (Semaine 1)
	admissionResponse := ValidatePod(admissionReviewRequested.Request)

	// 5. Préparation du JSON de réponse final
	admissionReviewResponse := AdmissionReview{
		Request:  admissionReviewRequested.Request, // On garde le contexte
		Response: admissionResponse,
	}

	// 6. Envoi de la réponse encodée en JSON vers Kubernetes
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(admissionReviewResponse)
}
