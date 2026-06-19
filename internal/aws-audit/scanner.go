package awsaudit

import (
	"log"
	"time"

	// On importe notre package config pour utiliser le cache
	"cyber-cloud-controller/internal/config"
)

type Resource struct {
	ID   string
	Type string
	Name string
}

type AuditResult struct {
	ResourceID string
	IsSafe     bool
	Alert      string
}

// On passe maintenant le cache en paramètre au worker
func worker(id int, jobs <-chan Resource, results chan<- AuditResult, cache *config.Cache) {
	for res := range jobs {
		// 1. VERIFICATION DU CACHE : Est-ce qu'on connaît déjà cette ressource ?
		if status, found := cache.Get(res.Name); found {
			log.Printf("[Worker %d] CACHE HIT ⚡ (Déjà scanné) pour %s. Résultat: %s", id, res.Name, status)

			// Si le cache dit que c'était "Danger", on renvoie l'alerte direct sans attendre
			isSafe := status == "Safe"
			alertMsg := ""
			if !isSafe {
				alertMsg := "CRITIQUE (Depuis le Cache): Faille détectée sur " + res.Name
				results <- AuditResult{ResourceID: res.ID, IsSafe: false, Alert: alertMsg}
				continue
			}
			results <- AuditResult{ResourceID: res.ID, IsSafe: true, Alert: alertMsg}
			continue
		}

		// 2. CACHE MISS : On fait le vrai scan lourd (1 seconde d'attente)
		log.Printf("[Worker %d] CACHE MISS ❌ (Nouveau scan) pour %s", id, res.Name)
		time.Sleep(1 * time.Second)

		result := AuditResult{ResourceID: res.ID, IsSafe: true}
		statusForCache := "Safe"

		if res.Type == "S3_Bucket" && res.Name == "bucket-finance-public" {
			result.IsSafe = false
			result.Alert = "CRITIQUE: Le Bucket S3 'bucket-finance-public' est ouvert sur Internet !"
			statusForCache = "Danger"
		}

		// 3. ENREGISTREMENT DANS LE CACHE pour la prochaine fois
		cache.Set(res.Name, statusForCache)
		results <- result
	}
}

// On ajoute le cache ici aussi
func RunConcurrentAudit(resources []Resource, cache *config.Cache) []AuditResult {
	numJobs := len(resources)
	jobs := make(chan Resource, numJobs)
	results := make(chan AuditResult, numJobs)

	numWorkers := 3
	for w := 1; w <= numWorkers; w++ {
		// On transmet le pointeur du cache à chaque travailleur
		go worker(w, jobs, results, cache)
	}

	for _, res := range resources {
		jobs <- res
	}
	close(jobs)

	var finalResults []AuditResult
	for i := 0; i < numJobs; i++ {
		res := <-results
		finalResults = append(finalResults, res)
	}

	return finalResults
}
