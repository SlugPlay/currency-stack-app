pipeline {
    agent none

    environment {
        DEPLOY_USER = credentials('app-pipeline-deploy-user')
        DEPLOY_HOST = credentials('app-pipeline-deploy-ip')
        DEPLOY_PORT = credentials('app-pipeline-deploy-port')
        IMAGE_BASE = 'slugplayworking/currency-app-min'
        IMAGE_TAG = "v0.1.$BUILD_NUMBER"
        IMAGE_NAME = "${env.IMAGE_BASE}:${env.IMAGE_TAG}"
        IMAGE_NAME_LATEST = "${env.IMAGE_BASE}:latest"
        DOCKERFILE_PATH = 'build/Dockerfile'
    }

    stages {
    //     stage('Linter Test') {
    //         agent {
    //             docker { image 'golangci/golangci-lint:v2.11.4' }
    //         }
    //         steps {
    //             gitlabCommitStatus(name: 'Linter Test') {
    //                 sh 'GOLANGCI_LINT_CACHE=/tmp/golangci-lint GOCACHE=/tmp/go-build GOMODCACHE=/tmp/mod golangci-lint run'
    //             }
    //         }
    //     }

    //     stage('Unit Test') {
    //         agent any
    //         steps {
    //             gitlabCommitStatus(name: 'Unit Test') {
    //                 sh 'echo "Unit Tests pass"'
    //             }
    //         }
    //     }

    //     stage('Build') {
    //         agent any
    //         steps {
    //             gitlabCommitStatus(name: 'Build') {
    //                 script {
    //                     if (env.gitlabBranch == 'main' || env.gitlabBranch == 'm.nasonov/basic-cicd') {
    //                         timeout(time: 1, unit: 'HOURS') {
    //                             input message: 'Build master image?', ok: 'Yes'
    //                     }

    //                     def dockerImage = docker.build("${env.IMAGE_NAME}", "-f ${env.DOCKERFILE_PATH} .")
    //                         docker.withRegistry('', 'dockerhub-creds') {
    //                             dockerImage.push()
    //                             dockerImage.push('latest')
    //                         }
    //                     }

    //                     echo "Pushed Docker Image: ${env.IMAGE_NAME}"
    //                 }
    //                 sh "docker rmi ${env.IMAGE_NAME} ${env.IMAGE_NAME_LATEST}"
    //             }
    //         }
    //     }

        stage('Deploy') {
            agent any
            when {
                expression { env.gitlabBranch == 'main' || env.gitlabBranch == 'm.nasonov/basic-cicd' }
            }
            steps {
                sshagent(credentials: ['app-pipeline-deploy-vm']) {
                    sh '''
                        ssh -o StrictHostKeyChecking=no -p ${env.DEPLOY_PORT} ${env.DEPLOY_USER}@${env.DEPLOY_HOST} <<'EOF'
                            pwd
                            whoami
                            ls -al
                    EOF
                    '''
                }
            }
        }
    }
    post {
        success { updateGitlabCommitStatus name: 'Pipeline', state: 'success' }
        failure { updateGitlabCommitStatus name: 'Pipeline', state: 'failed' }
        aborted { updateGitlabCommitStatus name: 'Pipeline', state: 'canceled' }
    }
}
