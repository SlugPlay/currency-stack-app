pipeline {
    agent any

    post {
      failure {
        updateGitlabCommitStatus name: 'Linter Test', state: 'failed'
      }
      success {
        updateGitlabCommitStatus name: 'Linter Test', state: 'success'
      }
      aborted {
        updateGitlabCommitStatus name: 'Linter Test', state: 'canceled'
      }
    }
    options {
      gitLabConnection('education-yadro-gitlab')
    }
    triggers {
        gitlab(triggerOnPush: true, triggerOnMergeRequest: true, branchFilterType: 'All')
    }

    stages {
        stage('Linter Test') {
            agent { docker { image 'golangci/golangci-lint:v2.11.4' } }
            updateGitlabCommitStatus name: 'Linter Test', state: 'running'
            steps {
                sh 'GOLANGCI_LINT_CACHE=/tmp/golangci-lint GOCACHE=/tmp/go-build GOMODCACHE=/tmp/mod golangci-lint run'
            }
            updateGitlabCommitStatus name: 'Linter Test', state: 'success'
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
