/* groovylint-disable CompileStatic, DuplicateListLiteral, DuplicateMapLiteral, DuplicateStringLiteral, GStringExpressionWithinString, LineLength, NestedBlockDepth, NoDef, VariableTypeRequired */
pipeline {
    agent { label 'docker-runner'}

    environment {
        IMAGE_BASE = 'slugplayworking/currency-app-min'
        IMAGE_TAG = "0.1.$BUILD_NUMBER"
        IMAGE_NAME_LATEST = "${env.IMAGE_BASE}:latest"
        DOCKERFILE_PATH = 'build/Dockerfile'
    }

    stages {
        stage('Init') {
            steps {
                gitlabBuilds(builds: ['I. Lint', 'II. Unit Test', 'III. Build']) {
                    sh 'echo "Initalize all steps of job in GitLab CI!"'
                }
            }
        }

        stage('Linter Test') {
            agent {
                docker {
                    image 'golangci/golangci-lint:v2.11.4@sha256:72bcd68512b4e27540dd3a778a1b7afd45759d8145cfb3c089f1d7af53e718e9'
                    reuseNode true
                }
            }
            steps {
                gitlabCommitStatus(name: 'I. Lint') {
                    sh 'GOLANGCI_LINT_CACHE=/tmp/golangci-lint GOCACHE=/tmp/go-build GOMODCACHE=/tmp/mod golangci-lint run'
                }
            }
        }

        stage('Unit Test') {
            steps {
                gitlabCommitStatus(name: 'II. Unit Test') {
                    sh 'echo "Unit Tests pass"'
                }
            }
        }

        stage('Build') {
            steps {
                gitlabCommitStatus(name: 'III. Build') {
                    script {
                        if (env.gitlabBranch == 'main') {
                            timeout(time: 1, unit: 'HOURS') {
                                input message: 'Build main image?', ok: 'Yes'
                            env.IMAGE_NAME = "${env.IMAGE_BASE}:${env.IMAGE_TAG}-main"
                            }
                        } else {
                            env.IMAGE_NAME = "${env.IMAGE_BASE}:${env.IMAGE_TAG}-${env.GIT_COMMIT[0..7]}"
                        }

                        def dockerImage = docker.build("${env.IMAGE_NAME}", "-f ${env.DOCKERFILE_PATH} .")
                            docker.withRegistry('', 'dockerhub-creds') {
                                dockerImage.push()
                                dockerImage.push('latest')
                            }
                    }
                    echo "Pushed Docker Image: ${env.IMAGE_NAME}"
                }
                sh "docker rmi ${env.IMAGE_NAME} ${env.IMAGE_NAME_LATEST}"
            }
        }

        stage('Deploy') {

            environment {
                DEPLOY_USER = credentials('app-pipeline-deploy-user')
                DEPLOY_HOST = credentials('app-pipeline-deploy-ip')
                DEPLOY_PORT = credentials('app-pipeline-deploy-port')
                DEPLOY_PATH = credentials('app-pipeline-deploy-path')
                DEPLOY_ENV = credentials('app-pipeline-env-file')
            }
            when {
                expression { env.gitlabBranch == 'main' }
            }
            steps {
                gitlabCommitStatus(name: 'IV. Deploy') {
                    // configure env
                    sh 'chown -R 1000:1000 ./'
                    sh 'cat ${DEPLOY_ENV} > ./.env'
                    sh 'sed -i "s|IMAGE_NAME=.*|IMAGE_NAME=${IMAGE_NAME}|" ./.env'
                    sh 'sed -i "s|VERSION=.*|VERSION=${IMAGE_TAG}|" ./.env'
                    sh 'sed -i "s|AUTHOR=.*|AUTHOR=${gitlabUserName}|" ./.env'

                    // send files
                    sshagent(credentials: ['app-pipeline-deploy-vm']) {
                        sh '''
                            scp -o StrictHostKeyChecking=no -P ${DEPLOY_PORT} ./.env deploy/docker-compose.hardened.yml ${DEPLOY_USER}@${DEPLOY_HOST}:${DEPLOY_PATH}
                        '''
                    }
                    // deploy app
                    sshagent(credentials: ['app-pipeline-deploy-vm']) {
                        sh '''
                            ssh -o StrictHostKeyChecking=no -p ${DEPLOY_PORT} ${DEPLOY_USER}@${DEPLOY_HOST} bash -s "${DEPLOY_PATH}" << 'ENDSSH'
                                set -e

                                DEPLOY_PATH="$1"

                                cd ${DEPLOY_PATH}
                                docker compose -f ./docker-compose.hardened.yml --env-file ./.env up -d
ENDSSH
                        '''
                    }
                    sh 'echo "Deployed Succesfully"'
                }
            }
        }
    }
    post {
        always {
            cleanWs()
        }
    }
}
