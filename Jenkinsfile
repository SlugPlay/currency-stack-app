/* groovylint-disable CompileStatic, DuplicateListLiteral, DuplicateMapLiteral, DuplicateStringLiteral, GStringExpressionWithinString, LineLength, NestedBlockDepth, NoDef, VariableTypeRequired */

@Library('jenkins-app-shared-library') _

pipeline {
    agent { label 'docker-runner' }

    stages {
        stage('init') {
            steps {
                script {
                    initStage()
                }
            }
        }

        stage('pre-build-tests') {
            parallel {
                stage('unit-test') {
                    steps {
                        unitTestsStage()
                    }
                }

                stage('lint-src-test') {
                    steps {
                        script {
                            lintSrcStage()
                        }
                    }
                }

                stage('lint-dockerfile-test') {
                    steps {
                        script {
                            lintDockerfileStage()
                        }
                    }
                }
            }
        }

        stage('pre-build-security') {
            parallel {
                stage('secret-detect') {
                    steps {
                        script {
                            secretDetectStage()
                            echo "ENTRYPOINT value: '${env.ENTRYPOINT}'"
                            echo "ENTRYPOINT is null: ${env.ENTRYPOINT == null}"
                            echo "All env vars:"
                            sh 'env | grep -E "ENTRYPOINT|ENVIRONMENT|IMAGE" || true'
                        }
                    }
                }

                // stage('SAST semgrep') {
                //     steps {
                //         script {
                //             sastSemgrepStage()
                //         }
                //     }
                // }

                stage('SAST gosec') {
                    steps {
                        script {
                            sastGosecStage()
                        }
                    }
                }
            }
        }

        stage('Build') {
            when {
                anyOf {
                    expression { env.ENTRYPOINT == 'tag' }
                    expression { env.ENTRYPOINT == 'main-branch' }
                    expression { env.ENTRYPOINT == 'merge-request' }
                }
            }
            steps {
                script {
                    buildStage()
                }
            }
        }

        stage('Publish') {
            when {
                anyOf {
                    expression { env.ENTRYPOINT == 'tag' }
                    expression { env.ENTRYPOINT == 'main-branch' }
                    expression { env.ENTRYPOINT == 'merge-request' }
                }
            }
            steps {
                script {
                    publishStage()
                }
            }
        }

        stage('SBOM-generating') {
            when {
                anyOf {
                    expression { env.ENTRYPOINT == 'tag' }
                    expression { env.ENTRYPOINT == 'main-branch' }
                    expression { env.ENTRYPOINT == 'merge-request' }
                }
            }
            steps {
                script {
                    sbomGeneratingStage()
                }
            }
        }

        stage('post-build-security'){
            when {
                anyOf {
                    expression { env.ENTRYPOINT == 'tag' }
                    expression { env.ENTRYPOINT == 'main-branch' }
                    expression { env.ENTRYPOINT == 'merge-request' }
                }
            }
            parallel{
                stage('container-scanning') {
                    steps {
                        script {
                            containerScanningStage()
                        }
                    }
                }

                stage('SCA-scanning') {
                    steps {
                        script {
                            scaScanningStage()
                        }
                    }
                }
            }
        }

        stage('deploy') {
            when {
                anyOf {
                    expression { env.ENTRYPOINT == 'tag' }
                    expression { env.ENTRYPOINT == 'main-branch' }
                }
            }
            steps {
                build job: 'currency-stack/app-deploy-pipeline',
                parameters: [
                    string(
                        name: 'IMAGE_TAG',
                        value: env.IMAGE_TAG
                    ),
                    string(
                        name: 'ENVIRONMENT',
                        value: env.ENVIROMENT
                    )
                ]
            }
        }
    }

    post {
        always {
            cleanWs()
            sh 'docker logout'
            sh 'docker system prune -f'
        }
    }
}
