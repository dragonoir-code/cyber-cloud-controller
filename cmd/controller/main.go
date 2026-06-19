package main

import (
	"log"
	"net/http"
	"time"

	"cyber-cloud-controller/internal/admission"
	awsaudit "cyber-cloud-controller/internal/aws-audit"
	"cyber-cloud-controller/internal/config" // Import de config pour le cache
)

func main() {
	http.HandleFunc("/health", handleHealthCheck)
	http.HandleFunc("/validate", admission.HandleAdmission)

	// 1. Initialisation unique de notre Cache de sécurité
	securityCache := config.NewCache()

	go func() {
		fakeAWSResources := []awsaudit.Resource{
			{ID: "1", Type: "S3_Bucket", Name: "bucket-finance-public"},
			{ID: "2", Type: "S3_Bucket", Name: "bucket-images-autorise"},
		}

		// --- PREMIER SCAN (Cache vide -> Doit prendre 1 à 2 secondes) ---
		log.Println("[CLOUD AUDIT] --- PREMIER SCAN ---")
		startTime := time.Now()
		awsaudit.RunConcurrentAudit(fakeAWSResources, securityCache)
		log.Printf("[CLOUD AUDIT] Premier scan terminé en %v", time.Since(startTime))

		// Intentionnellement, on attend un tout petit peu
		time.Sleep(500 * time.Millisecond)

		// --- DEUXIÈME SCAN (Cache plein -> Doit prendre 0 seconde !) ---
		log.Println("[CLOUD AUDIT] --- DEUXIÈME SCAN (Vérification Cache) ---")
		startTime2 := time.Now()
		awsaudit.RunConcurrentAudit(fakeAWSResources, securityCache)
		log.Printf("[CLOUD AUDIT] Deuxième scan terminé en %v ⚡⚡⚡", time.Since(startTime2))
	}()

	port := ":8443"
	certFile := "certs/server.crt"
	keyFile := "certs/server.key"
	log.Printf("Serveur de sécurité HTTPS démarré sur le port %s...", port)
	if err := http.ListenAndServeTLS(port, certFile, keyFile, nil); err != nil {
		log.Fatal(err)
	}
}

func handleHealthCheck(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("OK"))
}
