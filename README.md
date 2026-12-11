# ocpp-schema-gen

[ocpp](https://github.com/seanlee0923/ocpp)의
`v16`/`v201`/`v21` 패키지에 들어있는 387개의 생성 Go 파일이 Open Charge Alliance(OCA) 공식
JSON Schema를 실제로 충실히 반영하는지, 누구나 독립적으로 검증할 수 있게 만든 별도의
생성기입니다.

## 왜 필요한가

`ocpp`의 생성 타입은 원래 한 번 쓰고 버린 JavaScript 도구로 만들어졌고, 그 도구는
사용 후 의도적으로 삭제되어 git history에도 남아있지 않습니다. 남아있는 건 원본 OCA
스키마 ZIP의 SHA-256 checksum뿐입니다 (`ocpp/README.md`의 "OCA Schema 출처" 참고).

checksum은 "내려받은 원본 스키마가 조작되지 않았다"는 것만 증명할 뿐, "그 스키마로부터
실제로 생성된 Go 코드가 스키마의 제약 조건을 정확히 반영하는가"는 증명하지 못합니다.
이 저장소는 그 간극을 메우기 위해, 같은 checksum이 확인된 원본 스키마로부터
`ocpp`에 실제로 커밋되어 있는 파일과 **byte 단위로 동일한** 출력을 만들어내는
생성기를 처음부터 새로 구현한 것입니다. 즉 checksum이 아니라 이 저장소를 직접
실행해봄으로써, `ocpp`가 스키마를 충실히 옮겼다는 것을 스스로 확인할 수 있습니다.

## 검증된 범위

| OCPP 버전 | 대상 파일 수 | `ocpp`와 byte 단위 일치 |
| --- | --- | --- |
| 1.6 | 56 | ✅ |
| 1.6 Security Whitepaper (Edition 4) | 22 | ✅ |
| 2.0.1 (Edition 4) | 128 | ✅ |
| 2.1 (Edition 2) | 181 | ✅ |

모두 아래 "재현 방법"의 절차로 직접 재현 가능하며, 생성된 387개 파일 전체가
`ocpp`의 실제 커밋 파일과 diff 없이 일치함을 확인했습니다. 추가로, 생성된 파일들을
`ocpp`의 `v16`/`v201`/`v21` 자리에 그대로 갈아 끼운 뒤 `ocpp`의 실제 테스트
스위트(`internal/validation`의 검증 테스트 포함)를 그대로 돌려 동작까지 동일함을
확인했습니다.

## 재현 방법

```sh
# 1. 공식 ZIP을 내려받고 SHA-256을 검증한 뒤 압축을 풉니다.
./scripts/fetch.sh 1.6
./scripts/fetch.sh 2.0.1
./scripts/fetch.sh 2.1

# 2. Security Whitepaper의 스키마는 https://openchargealliance.org/my-oca/ocpp/ 에서
#    직접 내려받아 파일 경로를 넘깁니다.
./scripts/fetch.sh 1.6-security ~/Downloads/JSON_schemas.zip

# 3. Go 파일을 생성합니다. -out-dir은 비어 있거나 없는 디렉터리여야 합니다.
go run ./cmd/gen -version 1.6 -package v16 -out-dir .scratch/v16 \
  -schema-dir .scratch/ocpp1.6-raw/OCPP_1.6_documentation/schemas/json \
  -schema-dir .scratch/ocpp1.6-security-raw/schema
go run ./cmd/gen -version 2.0.1 -package v201 -out-dir .scratch/v201 \
  -schema-dir .scratch/ocpp2.0.1-raw/json/OCPP-2.0.1_part3_JSON_schemas
go run ./cmd/gen -version 2.1 -package v21 -out-dir .scratch/v21 \
  -schema-dir .scratch/ocpp2.1-raw/json/OCPP-2.1_part3_JSON_schemas

# 4. ocpp의 커밋된 파일과 비교합니다. 아무것도 출력되지 않으면 일치합니다.
for v in v16 v201 v21; do
  diff -rq .scratch/$v /path/to/ocpp/$v --exclude='*_test.go' --exclude=doc.go
done
```

`*_test.go`와 `doc.go`는 이 생성기의 대상이 아닙니다 (각각 손으로 작성된 테스트와
패키지 문서이며, 스키마에서 유도되지 않습니다).

생성기는 모르는 JSON Schema 키워드를 만나거나, 서로 다른 두 스키마가 같은 Go 타입
이름이 되면 코드를 만들지 않고 실패합니다. 제약이 조용히 빠지지 않게 하기 위해서입니다.

## 원본 스키마 SHA-256

- OCPP 1.6 all files and errata ZIP:
  `2a1d80284ca60449e85951fc55bc0538b5d45bd6f97c6d9228745acacb52c11b`
- OCPP 1.6 Security Whitepaper edition 4, `JSON_schemas.zip`:
  `5c69b84a5b4efe99d90a6c432034f726894c51a02203c274c00c361caf15a889`
- OCPP 2.0.1 `OCPP-2.0.1_part3_JSON_schemas.zip`:
  `6279c40b74929cce7fca439622194a8890a0d250de5665f3e4d80ef8529c51ce`
- OCPP 2.1 `OCPP-2.1_part3_JSON_schemas.zip`:
  `af012407f31f6e24600068c0f96759115a40eadcacb48e0a10eae8ccaf1cc499`

`scripts/fetch.sh`가 이 값들과 자동으로 대조하며, 값이 다르면 즉시 실패합니다.

2.0.1과 2.1은 전체 ZIP이 아니라 그 안의 JSON Schema ZIP을 확인합니다. OCA는 errata를
낼 때마다 전체 ZIP을 교체하지만 스키마 ZIP은 그대로이기 때문입니다. 그래서 `ocpp/README.md`에
적힌 전체 ZIP의 checksum(2026-07-16에 받은 배포본)과는 다릅니다.

## 구조

```
cmd/gen/               CLI 진입점 (-version, -schema-dir, -out-dir, -package)
internal/jsonschema/    JSON Schema 파서 (속성 선언 순서 보존, $ref/definitions 해석)
internal/codegen/       파싱된 스키마 → Go 소스 (구조체/enum/검증 리터럴/customData)
scripts/fetch.sh        공식 ZIP 다운로드 + checksum 검증 + 압축 해제
```

`.scratch/`는 `.gitignore`에 포함되어 있습니다 — OCA 저작권이 있는 스키마 원본이나
생성된 중간 산출물을 이 저장소에 커밋하지 않기 위해서입니다 (`ocpp` 자신도
동일한 정책을 따릅니다).

## 스코프 밖

- 이 저장소는 `ocpp`의 실제 빌드/재생성 파이프라인에 연결되어 있지 않습니다.
  `ocpp`의 `v16`/`v201`/`v21` 파일을 직접 교체하지 않으며, 재현 가능함을
  독립적으로 증명하는 용도입니다.
- OCPP 1.6/2.0.1/2.1 이외의 버전은 다루지 않습니다.

## 라이선스

MIT License — 이 저장소는 생성기 코드만 포함하며, OCA 저작권이 있는 스키마 내용은
포함하지 않습니다. OCPP 명세와 원본 JSON Schema의 저작권 및 라이선스는 Open Charge
Alliance에 있습니다.
