pipeline {
    agent none

    environment {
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
            agent {
                docker { image 'alpine:3.22' }
            }
            environment {
                DEPLOY_USER = credentials('app-pipeline-deploy-user')
                DEPLOY_HOST = credentials('app-pipeline-deploy-ip')
                DEPLOY_PORT = credentials('app-pipeline-deploy-port')
                DEPLOY_PATH = credentials('app-pipeline-deploy-path')
                DEPLOY_ENV = credentials ('app-pipeline-env-file')
            }
            when {
                expression { env.gitlabBranch == 'main' || env.gitlabBranch == 'm.nasonov/basic-cicd' }
            }
            steps {
                // add image name to env
                sh 'cp ${DEPLOY_ENV} ${WORKSPACE}/.env'
                sh 'echo "IMAGE_NAME=${IMAGE_NAME}" >> ${WORKSPACE}/.env'

                // send files
                sshagent(credentials: ['app-pipeline-deploy-vm']) {
                    sh '''
                        scp -o StrictHostKeyChecking=no -P ${DEPLOY_PORT} ${WORKSPACE}/.env deploy/docker-compose.hardened.yml ${DEPLOY_USER}@${DEPLOY_HOST}:${DEPLOY_PATH}
                    '''
                }
                // deploy app
                sshagent(credentials: ['app-pipeline-deploy-vm']) {
                    sh '''
                        ssh -o StrictHostKeyChecking=no -p ${DEPLOY_PORT} ${DEPLOY_USER}@${DEPLOY_HOST} '
                            cd ${DEPLOY_PATH}
                            docker compose -f ./docker-compose.hardened.yml --env-file ./.env up -d
                        '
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
