# ocpp-schema-gen

[github.com/seanlee0923/ocpp](https://github.com/seanlee0923/ocpp) (`ocpp-go`)의
`v16`/`v201`/`v21` 패키지에 들어있는 365개의 생성 Go 파일이 Open Charge Alliance(OCA) 공식
JSON Schema를 실제로 충실히 반영하는지, 누구나 독립적으로 검증할 수 있게 만든 별도의
생성기입니다.

## 왜 필요한가

`ocpp-go`의 생성 타입은 원래 한 번 쓰고 버린 JavaScript 도구로 만들어졌고, 그 도구는
사용 후 의도적으로 삭제되어 git history에도 남아있지 않습니다. 남아있는 건 원본 OCA
스키마 ZIP의 SHA-256 checksum뿐입니다 (`ocpp-go/README.md`의 "OCA Schema 출처" 참고).

checksum은 "내려받은 원본 스키마가 조작되지 않았다"는 것만 증명할 뿐, "그 스키마로부터
실제로 생성된 Go 코드가 스키마의 제약 조건을 정확히 반영하는가"는 증명하지 못합니다.
이 저장소는 그 간극을 메우기 위해, 같은 checksum이 확인된 원본 스키마로부터
`ocpp-go`에 실제로 커밋되어 있는 파일과 **byte 단위로 동일한** 출력을 만들어내는
생성기를 처음부터 새로 구현한 것입니다. 즉 checksum이 아니라 이 저장소를 직접
실행해봄으로써, `ocpp-go`가 스키마를 충실히 옮겼다는 것을 스스로 확인할 수 있습니다.

## 검증된 범위

| OCPP 버전 | 대상 파일 수 | `ocpp-go`와 byte 단위 일치 |
| --- | --- | --- |
| 1.6 | 56 | ✅ |
| 2.0.1 (Edition 4) | 128 | ✅ |
| 2.1 (Edition 2) | 181 | ✅ |

세 버전 모두 아래 "재현 방법"의 절차로 직접 재현 가능하며, 생성된 365개 파일 전체가
`ocpp-go`의 실제 커밋 파일과 diff 없이 일치함을 확인했습니다. 추가로, 생성된 파일들을
`ocpp-go`의 `v16`/`v201`/`v21` 자리에 그대로 갈아 끼운 뒤 `ocpp-go`의 실제 테스트
스위트(`internal/validation`의 검증 테스트 포함)를 그대로 돌려 동작까지 동일함을
확인했습니다.

## 재현 방법

```sh
# 1. 공식 스키마 ZIP을 내려받고 SHA-256을 검증한 뒤 압축을 풉니다.
./scripts/fetch.sh 1.6      # 또는 2.0.1 / 2.1

# 2. 해당 버전의 스키마로부터 Go 파일을 생성합니다.
go run ./cmd/gen \
  -version 1.6 \
  -schema-dir .scratch/ocpp1.6-raw/OCPP_1.6_documentation/schemas/json \
  -out-dir   .scratch/out16 \
  -package   v16

# 2.0.1 / 2.1은 fetch.sh가 출력하는 "Schema files:" 경로를 -schema-dir로 사용하세요.
# (내부적으로 한 겹 더 중첩된 ZIP을 풀어야 해서 경로가 한 단계 더 깊습니다.)

# 3. ocpp-go를 checkout해 둔 상태에서, 생성 결과가 실제 커밋 파일과 동일한지 diff로 비교합니다.
diff -rq .scratch/out16 /path/to/ocpp-go/v16 --exclude='*_test.go' --exclude=doc.go
```

`*_test.go`와 `doc.go`는 이 생성기의 대상이 아닙니다 (각각 손으로 작성된 테스트와
패키지 문서이며, 스키마에서 유도되지 않습니다).

## 원본 스키마 SHA-256 (`ocpp-go/README.md`와 동일)

- OCPP 1.6 all files and errata ZIP:
  `2a1d80284ca60449e85951fc55bc0538b5d45bd6f97c6d9228745acacb52c11b`
- OCPP 2.0.1 Edition 4 all files ZIP:
  `192482c82a5e27a2319d2142be2d8c074b68a22851ff5a12d0541efc1eda775a`
- OCPP 2.1 Edition 2 all files ZIP:
  `a306ddcca06936ba9de3c1c436d728fc74289367aa1c393f73b0deb2180c217e`

`scripts/fetch.sh`가 다운로드 직후 이 값들과 자동으로 대조하며, 값이 다르면 즉시
실패합니다.

## 구조

```
cmd/gen/               CLI 진입점 (-version, -schema-dir, -out-dir, -package)
internal/jsonschema/    JSON Schema 파서 (속성 선언 순서 보존, $ref/definitions 해석)
internal/codegen/       파싱된 스키마 → Go 소스 (구조체/enum/검증 리터럴/customData)
scripts/fetch.sh        공식 ZIP 다운로드 + checksum 검증 + 압축 해제
```

`.scratch/`는 `.gitignore`에 포함되어 있습니다 — OCA 저작권이 있는 스키마 원본이나
생성된 중간 산출물을 이 저장소에 커밋하지 않기 위해서입니다 (`ocpp-go` 자신도
동일한 정책을 따릅니다).

## 스코프 밖

- 이 저장소는 `ocpp-go`의 실제 빌드/재생성 파이프라인에 연결되어 있지 않습니다.
  `ocpp-go`의 `v16`/`v201`/`v21` 파일을 직접 교체하지 않으며, 재현 가능함을
  독립적으로 증명하는 용도입니다.
- OCPP 1.6/2.0.1/2.1 이외의 버전은 다루지 않습니다.

## 라이선스

MIT License — 이 저장소는 생성기 코드만 포함하며, OCA 저작권이 있는 스키마 내용은
포함하지 않습니다. OCPP 명세와 원본 JSON Schema의 저작권 및 라이선스는 Open Charge
Alliance에 있습니다.
