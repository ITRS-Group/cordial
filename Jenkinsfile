// Snapshot and release pipeline for cordial.
// Publishing decisions live in utils/ci/release-state.sh; this file only wires
// the steps together. The release procedure and manual recovery steps are in
// utils/ci/README.md.
@Library('ITRS-shared-pipelines') _

def buildMessage() {
  def message = "${currentBuild.fullDisplayName}"

  if (env.CHANGE_TITLE) {
    message += "\n${env.CHANGE_TITLE}"
  }

  def commit = "${env.GIT_COMMIT}".take(8)
  message += "\n${commit} ${env.GIT_COMMIT_AUTHOR}"
  message += "\n${env.GIT_COMMIT_MSG}"
  message += "\n<${env.RUN_DISPLAY_URL}|Jenkins>"

  if (env.CHANGE_URL) {
    message += " | <${env.CHANGE_URL}|Pull Request>"
  }

  return message
}

pipeline {

  agent {
    label 'JENKINS_SWARM_NODE'
  }

  options {
    ansiColor('xterm')
    timestamps()
    buildDiscarder(logRotator(numToKeepStr: '10', artifactNumToKeepStr: '3'))
    timeout(time: 90, unit: 'MINUTES')
    disableConcurrentBuilds()
  }

  stages {
    stage('Init') {
      steps {
        script {
          env.GIT_COMMIT_MSG = sh (script: 'git log -1 --pretty=%B', returnStdout: true).take(75).trim()
          env.GIT_COMMIT_AUTHOR = sh (script: 'git log -1 --pretty=%an', returnStdout: true).trim()

          // release-state.sh fails (non-zero exit) on a bad VERSION or an
          // unreachable remote, which correctly fails this stage.
          def out = ''
          withCredentials([gitUsernamePassword(credentialsId: '4740e5bf-cf36-4dd4-a107-e885dbe91805')]) {
            out = sh (script: 'sh utils/ci/release-state.sh', returnStdout: true)
          }

          def state = [:]
          out.split('\n').each { line ->
            def i = line.indexOf('=')
            if (i > 0) {
              state[line.substring(0, i)] = line.substring(i + 1).trim()
            }
          }

          env.CORDIAL_VERSION = state['VERSION']
          env.MAVEN_VERSION = state['MAVEN_VERSION']
          env.KIND = state['KIND']
          env.RELEASE_STATE = state['RELEASE_STATE']
          env.TAG_COMMIT = state['TAG_COMMIT'] ?: ''
          env.PUBLISH = (env.RELEASE_STATE != 'released') ? 'true' : 'false'

          if (env.RELEASE_STATE == 'released') {
            def releasedMsg = "${env.CORDIAL_VERSION} is already released at ${env.TAG_COMMIT}; bump VERSION to the next -dev to resume publishing"
            // Only publishing branches go UNSTABLE; PR builds just log it so
            // they do not report a failing status after every release.
            if (env.BRANCH_NAME == 'main' || env.BRANCH_NAME.startsWith('support/')) {
              unstable(releasedMsg)
            } else {
              echo releasedMsg
            }
          }
          currentBuild.description = "${env.CORDIAL_VERSION} (${env.KIND})"
        }
      }
    }

    stage('Test') {
      steps {
        sh 'make test'
      }
    }

    stage('Package') {
      when {
        anyOf {
          branch 'main'
          branch 'support/*'
        }
      }
      steps {
        // stale files from an earlier build would otherwise survive docker cp
        sh 'rm -rf release-*'
        sh 'make package'
        archiveArtifacts artifacts: "release-${CORDIAL_VERSION}/**", fingerprint: true
      }
    }

    stage('Publish to Nexus') {
      when {
        allOf {
          anyOf {
            branch 'main'
            branch 'support/*'
          }
          expression { env.PUBLISH == 'true' }
        }
      }
      steps {
        withMaven(maven: "MAVEN_3.9.x", mavenSettingsConfig: 'c2-maven-settings') {
          sh "sh utils/ci/nexus-deploy.sh release-${CORDIAL_VERSION}/cordial-${CORDIAL_VERSION}.tar.gz ${MAVEN_VERSION}"
        }
      }
    }

    // If this fails after Nexus succeeded, upload by hand: a re-run is rejected
    // by the Nexus releases repository. See utils/ci/README.md.
    stage('Publish to resources website') {
      when {
        allOf {
          anyOf {
            branch 'main'
            branch 'support/*'
          }
          expression { env.PUBLISH == 'true' }
          expression { env.KIND == 'release' }
        }
      }
      steps {
        withMaven(maven: 'MAVEN_3.9.x', mavenSettingsConfig: 'c2-maven-settings') {
          script {
            binary.upload("release-${CORDIAL_VERSION}/cordial-${CORDIAL_VERSION}.tar.gz", "itrs-geneos", "cordial", "${MAVEN_VERSION}", true)
          }
        }
      }
    }

    // If the push fails, push the tag by hand. See utils/ci/README.md.
    stage('Tag') {
      when {
        allOf {
          anyOf {
            branch 'main'
            branch 'support/*'
          }
          expression { env.KIND == 'release' }
          expression { env.RELEASE_STATE == 'new' }
        }
      }
      steps {
        withCredentials([gitUsernamePassword(credentialsId: '4740e5bf-cf36-4dd4-a107-e885dbe91805')]) {
          sh "git push origin \"HEAD:refs/tags/${CORDIAL_VERSION}\""
        }
      }
    }
  }

  post {
    success {
      slackSend (
        botUser: true,
        channel: '#collection2-ci',
        color: '#00ff00',
        message: "SUCCESSFUL: " + buildMessage()
      )
    }
    unstable {
      slackSend (
        botUser: true,
        channel: '#collection2-ci',
        color: '#ffaa00',
        message: "UNSTABLE: " + buildMessage()
      )
    }
    failure {
      slackSend (
        botUser: true,
        channel: '#collection2-ci',
        color: '#ff0000',
        message: "FAILURE: " + buildMessage()
      )
    }
    cleanup {
      sh 'make clean || true'
    }
  }
}
