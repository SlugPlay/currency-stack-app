/* groovylint-disable CompileStatic, DuplicateListLiteral, DuplicateMapLiteral, DuplicateStringLiteral, GStringExpressionWithinString, LineLength, NestedBlockDepth, NoDef, VariableTypeRequired */

@Library('jenkins-app-shared-library') _

pipeline {
    agent { label 'docker-runner'}

    stages {
        // stage('init') {
        //     steps {
        //         initStage()
        //     }
        // }

        stage('pre-build-tests'){
            parallel{
                stage('unit-test') {
                    steps {
                        unitTestsStage()
                    }
                }

                stage('lint-src-test') {
                    agent {
                        docker {
                            image 'golangci/golangci-lint:v2.11.4@sha256:72bcd68512b4e27540dd3a778a1b7afd45759d8145cfb3c089f1d7af53e718e9'
                            reuseNode true
                        }
                    }
                    steps {
                        lintSrcStage()
                    }
                }

                stage('lint-dockerfile-test') {
                    steps {
                        lintDockerfileStage()
                    }
                }
            }
        }

        stage('pre-build-security'){
            parallel{
                stage('secret-detect') {
                    steps {
                        script {
                            secretDetectStage()
                        }
                    }
                }

                stage('SAST') {
                    steps {
                        script {
                            sastStage()
                        }
                    }
                }
            }
        }

    //     stage('Build') {
    //         steps {
    //             script {
    //                 buildStage()
    //             }
    //         }
    //     }

    //     stage('post-build-security'){
    //         parallel{
    //             stage('container-scanning') {
    //                 steps {
    //                     containerScanningStage()
    //                 }
    //             }

    //             stage('SCA-scanning') {
    //                 steps {
    //                     scaScanningStage()
    //                 }
    //             }

    //             stage('SBOM-generating') {
    //                 steps {
    //                     sbomGeneratingStage()
    //                 }
    //             }
    //         }
    //     }

    //     stage('publish') {
    //         steps{
    //             publishStage()
    //         }
    //     }
    }

    post {
        always {
            cleanWs()
        }
    }
}
