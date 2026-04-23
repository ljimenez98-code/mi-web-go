pipeline { 
    agent any 
    stages { 
        stage('Checkout') { 
            steps { 
                git branch: 'principal', url: 'https://github.com/ljimenez98-code/mi-web-go.git' 
            } 
        } 
        stage('Build Docker Image') { 
            steps { 
                sh 'docker build -t mi-web-uoc:latest .' 
            } 
        } 
        stage('Deploy to Kubernetes') { 
            steps { 
                sh 'kubectl apply -f k8s/deployment.yaml' 
                sh 'kubectl apply -f k8s/service.yaml' 
            } 
        } 
    } 
} 
