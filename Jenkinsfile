pipeline {
    agent any

    options {
        timestamps()
        disableConcurrentBuilds()
    }

    stages {
        stage('Checkout') {
            steps {
                checkout scm
            }
        }

        stage('Backend Verify') {
            steps {
                dir('server') {
                    sh 'gofmt -l .'
                    sh 'go vet ./...'
                    sh 'go test -count=1 ./...'
                }
            }
        }

        stage('Frontend Verify') {
            steps {
                dir('client') {
                    sh 'npm ci'
                    sh 'npm run lint'
                    sh 'npm run build'
                }
            }
        }

        stage('Docker Build & Deploy') {
            steps {
                sh 'docker compose build --pull'
                sh 'docker compose up -d --remove-orphans'
                sh 'docker compose exec -T api /usr/local/bin/rentsync-seed || true'
            }
        }

        stage('Health Check') {
            steps {
                sh 'sleep 3'
                sh 'curl -fsS http://localhost/api/v1/auth/demo'
            }
        }
    }

    post {
        failure {
            sh 'docker compose logs --tail=50 api web || true'
        }
    }
}
