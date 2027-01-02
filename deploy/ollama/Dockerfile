# The embedding runtime of the level-up worker (LGN-752). The pinned release
# lives on this line and nowhere else; the deployment's checks read it. The
# model is baked in at build time, so the container downloads nothing when it
# runs. The CI image job fails when the model digest differs from the one in
# backend/internal/rules/data/vectors.bin (.github/workflows/ci-images.yml).
FROM ollama/ollama:0.40.26

ENV OLLAMA_MODELS=/models

COPY pull-model.sh /usr/local/bin/legnaris-pull-model
RUN legnaris-pull-model embeddinggemma:300m
