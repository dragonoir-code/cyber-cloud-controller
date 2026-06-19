package config

import (
	"sync"
)

// Cache représente notre mini-Redis sécurisé pour les Goroutines
type Cache struct {
	mu    sync.Mutex        // Le verrou (Mutex) pour éviter les crashs de concurrence
	store map[string]string // Le dictionnaire contenant nos données {"nom": "verdict"}
}

// NewCache initialise notre dictionnaire en mémoire
func NewCache() *Cache {
	return &Cache{
		store: make(map[string]string),
	}
}

// Set ajoute ou met à jour une information dans le cache de manière sécurisée
func (c *Cache) Set(key string, value string) {
	c.mu.Lock()         // On ferme le verrou : personne d'autre ne peut toucher à la mémoire
	defer c.mu.Unlock() // Go ouvrira automatiquement le verrou dès que la fonction sera terminée

	c.store[key] = value
}

// Get récupère une information du cache.
// Retourne la valeur et un booléen (true si trouvé, false si inconnu)
func (c *Cache) Get(key string) (string, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	val, found := c.store[key]
	return val, found
}
