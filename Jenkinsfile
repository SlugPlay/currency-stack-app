/* groovylint-disable CompileStatic, DuplicateListLiteral, DuplicateMapLiteral, DuplicateStringLiteral, GStringExpressionWithinString, LineLength, NestedBlockDepth, NoDef, VariableTypeRequired */

@Library('jenkins-app-shared-library') _

pipeline {
    agent { label 'docker-runner' }

    environment {
        CI_REGISTRY = 'education-git.yadro.com:5050/education/devops/2026/m.nasonov/currency-stack/app'
        IMAGE_BASE = "${CI_REGISTRY}/currency-app-min"
        IMAGE_TAG = "${env.TAG_NAME ?: env.GIT_COMMIT[0..7]}"
        IMAGE_NAME = "${IMAGE_BASE}:${IMAGE_TAG}"

        IMAGE_NAME_LATEST = "${env.IMAGE_BASE}:latest"
        DOCKERFILE_PATH = 'build/Dockerfile'
    }

    stages {
        // stage('init') {
        //     steps {
        //         initStage()
        //     }
        // }

        // stage('pre-build-tests') {
        //     parallel {
        //         stage('unit-test') {
        //             steps {
        //                 unitTestsStage()
        //             }
        //         }

        //         stage('lint-src-test') {
        //             steps {
        //                 script {
        //                     lintSrcStage()
        //                 }
        //             }
        //         }

        //         stage('lint-dockerfile-test') {
        //             steps {
        //                 script {
        //                     lintDockerfileStage()
        //                 }
        //             }
        //         }
        //     }
        // }

        // stage('pre-build-security') {
        //     parallel {
        //         stage('secret-detect') {
        //             steps {
        //                 script {
        //                     secretDetectStage()
        //                 }
        //             }
        //         }

        //         stage('SAST') {
        //             steps {
        //                 script {
        //                     sastStage()
        //                 }
        //             }
        //         }
        //     }
        // }

        stage('Build') {
            steps {
                script {
                    buildStage()
                }
            }
        }

        stage('Push') {
            steps {
                script {
                    pushStage()
                }
            }
        }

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
