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

    //     stage('pre-build-security'){
    //         parallel{
    //             stage('secret-detect') {
    //                 steps {
    //                     secretDetectStage()
    //                 }
    //             }

    //             stage('SAST') {
    //                 steps {
    //                     sastStage()
    //                 }
    //             }
    //         }
    //     }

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
