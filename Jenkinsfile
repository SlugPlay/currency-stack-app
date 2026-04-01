pipeline {
    agent any

    stages {
        stage('Linter Test') {
            agent { docker { image 'golangci/golangci-lint:v2.11.4' } }
            steps {
                sh 'export GOLANGCI_LINT_CACHE=/tmp/golangci-lint'
                sh 'export GOCACHE=/tmp/go-build'
                sh 'export GOMODCACHE=/tmp/mod go-build'
                sh 'golangci-lint run'
            }
        }

        stage('Unit Test') {
            steps {
                sh 'whoami && pwd'

            }
        }

        // stage('Integration Test') {
        //     steps {
        //         mvn 'verify -DskipUnitTests -Parq-wildfly-swarm '
        //     }
        // }
    }

}
