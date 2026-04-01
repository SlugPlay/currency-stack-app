pipeline {
    agent any

    stages {
        stage('Linter Test') {
            agent { docker { image 'golang:1.26.1-alpine3.23' } }
            steps {
                sh 'go version'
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
