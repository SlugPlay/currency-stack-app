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
            steps {
                script {
                    buildStage()
                }
            }
        }

        stage('Publish') {
            steps {
                script {
                    publishStage()
                }
            }
        }

        stage('SBOM-generating') {
            steps {
                script {
                    sbomGeneratingStage()
                }
            }
        }

        stage('post-build-security'){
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
            steps {
                build job: 'app-deploy-pipeline',
                parameters: [
                    string(
                        name: 'IMAGE_TAG',
                        defaultValue: 'scriptcrunch',
                        value: env.IMAGE_TAG
                    ),
                    choice(
                        choices: ['staging', 'production'],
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
