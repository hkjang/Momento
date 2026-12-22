package main

import (
	"context"
	"flag"
	"fmt"
	"io"

	"github.com/hkjang/Momento/internal/database"
	"github.com/jackc/pgx/v5/pgxpool"
)

const partitionUsage = `사용법: momento partition <명령>

  status          raw_events 저장 방식과 파티션 목록, 전환을 막는 조건을 보여 줍니다. 아무것도 바꾸지 않습니다.
  apply  [-yes]   월별 파티션으로 전환합니다. -yes 없이는 할 일만 보여 줍니다.
  revert [-yes] [-force]
                  한 테이블로 되돌립니다. 파티션을 모르는 이전 버전으로 내리기 전에 실행합니다.
`

// partitionCommand runs `momento partition …` and returns the exit code. It is a
// command and not a migration, because splitting the largest table of a service
// is something to start on purpose, with somebody watching.
func partitionCommand(ctx context.Context, db *pgxpool.Pool, args []string, out io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(out, partitionUsage)
		return 2
	}
	flags := flag.NewFlagSet("partition", flag.ContinueOnError)
	flags.SetOutput(out)
	flags.Usage = func() { fmt.Fprint(out, partitionUsage) }
	yes := flags.Bool("yes", false, "")
	force := flags.Bool("force", false, "")
	if err := flags.Parse(args[1:]); err != nil {
		return 2
	}
	say := func(format string, values ...any) { fmt.Fprintf(out, "· "+format+"\n", values...) }
	fail := func(err error) int {
		fmt.Fprintln(out, "실패:", err)
		return 1
	}
	status, err := database.EventPartitions(ctx, db)
	if err != nil {
		return fail(err)
	}
	switch args[0] {
	case "status":
		printPartitions(out, status)
		return 0
	case "apply":
		if !*yes {
			printPartitions(out, status)
			if !status.Partitioned && len(status.Problems) == 0 {
				fmt.Fprintf(out, "\n지금 테이블을 옮기지 않고 %s 이전 구간의 파티션으로 붙입니다. 추가 디스크는 필요하지 않습니다.\n실행하려면 -yes를 붙이십시오.\n", status.Boundary.Format("2006-01-02"))
			}
			return 0
		}
		if err := database.PartitionEvents(ctx, db, say); err != nil {
			return fail(err)
		}
	case "revert":
		if !*yes {
			printPartitions(out, status)
			fmt.Fprintln(out, "\n기존 테이블 이후에 쌓인 이벤트를 되돌려 넣습니다. 그동안 수집은 대기열에 쌓이고 리포트는 기다립니다.\n실행하려면 -yes를 붙이십시오.")
			return 0
		}
		if err := database.RevertPartitions(ctx, db, *force, say); err != nil {
			return fail(err)
		}
	default:
		fmt.Fprint(out, partitionUsage)
		return 2
	}
	if status, err = database.EventPartitions(ctx, db); err != nil {
		return fail(err)
	}
	fmt.Fprintln(out, "완료했습니다.")
	printPartitions(out, status)
	return 0
}

func printPartitions(out io.Writer, status database.PartitionStatus) {
	if status.Partitioned {
		fmt.Fprintln(out, "저장 방식: 월별 파티션")
	} else {
		fmt.Fprintln(out, "저장 방식: 한 테이블")
	}
	for _, leaf := range status.Leaves {
		span := "전체 기간"
		switch {
		case leaf.Default:
			span = "나머지"
		case leaf.From != nil && leaf.To != nil:
			span = leaf.From.UTC().Format("2006-01-02") + " ~ " + leaf.To.UTC().Format("2006-01-02")
		case leaf.To != nil:
			span = "~ " + leaf.To.UTC().Format("2006-01-02")
		}
		fmt.Fprintf(out, "  %-24s %-26s 약 %d행  %.1f MB\n", leaf.Name, span, leaf.Rows, float64(leaf.Bytes)/(1<<20))
	}
	for _, warning := range status.Warnings {
		fmt.Fprintln(out, "주의:", warning)
	}
	for _, problem := range status.Problems {
		fmt.Fprintln(out, "전환 불가:", problem)
	}
}
