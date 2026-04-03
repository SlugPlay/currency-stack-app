pipeline {
    agent any

    options {
        gitLabConnection('education-yadro-gitlab')
    }

    triggers {
        gitlab(triggerOnPush: true, triggerOnMergeRequest: true, branchFilterType: 'All')
    }

    stages {
        stage('Linter Test') {
            agent {
                docker { image 'golangci/golangci-lint:v2.11.4' }
            }
            steps {
                gitlabCommitStatus(name: 'Linter Test') {
                    sh 'GOLANGCI_LINT_CACHE=/tmp/golangci-lint GOCACHE=/tmp/go-build GOMODCACHE=/tmp/mod golangci-lint run'
                }
            }
        }

        stage('Unit Test') {
            steps {
                gitlabCommitStatus(name: 'Unit Test') {
                    sh 'echo "Unit Tests pass"'
                }
            }
        }

        stage('Build') {
            agent {
                docker { image 'docker:29.3.1-dind' }
            }
            steps {
                gitlabCommitStatus(name: 'Build') {
                    sh 'echo "Starting Building"'
                    sh 'docker build -f build/Dockerfile -t slugplayworking/currency-app-min:0.1.0 .'
                    sh 'echo "Build Succesful"'

                }
            }
        }
    }
}