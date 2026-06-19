## ⚡ Guide de Démarrage Rapide
### 1. Cloner le projet et générer les certificats
```bash
git clone [https://github.com/ton-username/cyber-cloud-controller.git](https://github.com/ton-username/cyber-cloud-controller.git)
cd cyber-cloud-controller

```
*(Générer les fichiers server.crt et server.key dans un dossier nommé certs/ à l'aide d'un script de génération natif en Go).*
### 2. Lancement en mode Développement (Local)
Pour lancer l'application directement depuis ton environnement de dev :
```bash
go run cmd/controller/main.go

```
*Le terminal affichera le comportement du scanner concurrent, la détection des failles AWS sur le premier scan, puis la bascule instantanée sur le cache (0s) lors du second scan.*
### 3. Lancement en mode Production (Docker)
Pour construire l'image Docker multi-stage sécurisée et l'exécuter de manière isolée sur le port HTTPS standard :
```bash
# Construction de l'image
docker build -t cyber-cloud-controller:v1 .

# Exécution du conteneur en arrière-plan
docker run -d -p 8443:8443 --name mon-cyber-controller cyber-cloud-controller:v1

# Consulter les logs d'audit interne
docker logs mon-cyber-controller

```
## 🛡️ Simulation de Tests Sécurité (cURL)
Pour valider le comportement du contrôleur d'admission face à une demande de déploiement Kubernetes frauduleuse, tu peux exécuter la commande suivante depuis ton système hôte :
```bash
curl -k -X POST -H "Content-Type: application/json" -d '{
  "request": {
    "uid": "test-docker-pirate",
    "object": {
      "metadata": { "name": "pod-isole-docker" },
      "spec": {
        "containers": [{
          "name": "hacker-container",
          "securityContext": { "privileged": true }
        }]
      }
    }
  }
}' https://localhost:8443/validate

```
**Réponse interceptée et renvoyée par le conteneur Go :**
```json
{
  "request": { ... },
  "response": {
    "uid": "test-docker-pirate",
    "allowed": false,
    "status": {
      "code": 403,
      "message": "ALERTE CYBER : Le conteneur '\''hacker-container'\'' demande des privilèges root (Privileged: true). Déploiement refusé pour des raisons de sécurité Cloud."
    }
  }
}

