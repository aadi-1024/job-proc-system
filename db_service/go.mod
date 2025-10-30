module job-proc-db-service

require job-proc-mq v0.0.0

require job-proc-workers v0.0.0

require job-proc-db v0.0.0

require (
	github.com/jackc/pgpassfile v1.0.0 // indirect
	github.com/jackc/pgservicefile v0.0.0-20240606120523-5a60cdf6a761 // indirect
	github.com/jackc/pgx/v5 v5.6.0 // indirect
	github.com/jackc/puddle/v2 v2.2.2 // indirect
	github.com/jinzhu/inflection v1.0.0 // indirect
	github.com/jinzhu/now v1.1.5 // indirect
	golang.org/x/sync v0.17.0 // indirect
	golang.org/x/text v0.30.0 // indirect
	gorm.io/driver/postgres v1.6.0 // indirect
	gorm.io/gorm v1.31.0 // indirect
)

require (
	github.com/klauspost/compress v1.18.0 // indirect
	github.com/pierrec/lz4/v4 v4.1.22 // indirect
	github.com/twmb/franz-go v1.20.0 // indirect
	github.com/twmb/franz-go/pkg/kadm v1.17.0 // indirect
	github.com/twmb/franz-go/pkg/kmsg v1.12.0 // indirect
	golang.org/x/crypto v0.43.0 // indirect
	job-proc-models v0.0.0
)

replace job-proc-db v0.0.0 => ../db

replace job-proc-models v0.0.0 => ../models

replace job-proc-mq v0.0.0 => ../mq

replace job-proc-workers v0.0.0 => ../worker_pool

go 1.24.2
