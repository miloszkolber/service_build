# Verification

Revision `326c7cd70a2c` passed Go tests and vet, repository documentation and Python policy tests, and strict OpenSpec validation. Actions [52640537821](https://github.com/miloszkolber/service_build/actions/runs/52640537821) checked discovery without wake, HTTP passthrough to a real Docker fixture and automatic container exit before publishing matching commit and latest manifests `sha256:3e43e3992e8fbed58135c194d2f2eab7704a5fcdf7f1dc0f214423df31a61bfd`. This fixture does not test GPU placement. The deployment owner verifies runtime combinations.
