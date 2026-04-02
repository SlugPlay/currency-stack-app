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
                    sh 'udionoh --help'
                }
            }
        }

        stage('Build') {
            steps {
                gitlabCommitStatus(name: 'Build') {
                    sh 'whoami && pwd'
                    sh 'echo "Build"'
                }
            }
        }
    }

    post {
        failure {
            updateGitlabCommitStatus name: 'Pipeline', state: 'failed'
        }
        success {
            updateGitlabCommitStatus name: 'Pipeline', state: 'success'
        }
        aborted {
            updateGitlabCommitStatus name: 'Pipeline', state: 'canceled'
        }
    }
}