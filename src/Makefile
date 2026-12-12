IMAGE=docker-hits
IMAGE_VERSION=1.3.0
GOVERSION=1.26

target:
	buildah build --build-arg IMAGE_VERSION=${IMAGE_VERSION} --build-arg GOVERSION=${GOVERSION} -t ${IMAGE}:${IMAGE_VERSION} .
	#buildah login docker.io
	buildah push ${IMAGE}:${IMAGE_VERSION} gounix/${IMAGE}:${IMAGE_VERSION}

