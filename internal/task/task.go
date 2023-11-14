package task

import (
	"context"
	"github.com/bitstormhub/bitstorm/lotterysvr/internal/conf"
	"github.com/bitstormhub/bitstorm/lotterysvr/internal/service"
	"github.com/go-co-op/gocron"
	"github.com/google/wire"
	"time"
)

// ProviderSet is service providers.
var ProviderSet = wire.NewSet(NewTaskServer, NewJobsConf)

type TaskServer struct {
	// 需要修改成自己的service
	service   *service.LotteryService
	scheduler *gocron.Scheduler
	jobs      Jobs
	conf      JobsConf
}

type job func()
type JobConf struct {
	name string
	time int
}

type Jobs *[]job
type JobsConf *[]JobConf

func NewJobsConf(c *conf.Server) JobsConf {
	var jobsConf JobsConf = new([]JobConf)
	for _, task := range c.GetTask() {
		jobConf := JobConf{
			name: task.Name,
			time: int(task.Time),
		}
		*jobsConf = append(*jobsConf, jobConf)
	}

	return jobsConf
}

func (t *TaskServer) Start(ctx context.Context) error {
	for i, job := range *t.jobs {
		name, time := (*t.conf)[i].name, (*t.conf)[i].time
		_, err := t.scheduler.Name(name).Every(time).Minute().Do(job)
		if err != nil {
			return err
		}
	}

	t.scheduler.StartBlocking()
	return nil
}

func (t *TaskServer) Stop(ctx context.Context) error {
	t.scheduler.StopBlockingChan()
	return nil
}

func newJobs(jobs ...job) Jobs {
	return &jobs
}

func NewTaskServer(s *service.LotteryService, jobsConf JobsConf) *TaskServer {

	scheduler := gocron.NewScheduler(time.Local)
	ts := &TaskServer{
		service:   s,
		conf:      jobsConf,
		scheduler: scheduler,
	}

	// 修改，添加job
	ts.jobs = newJobs(ts.job1)
	return ts
}

func (t *TaskServer) job1() {
	t.service.CronJobResetIPLotteryNumsTask()
}

func (t *TaskServer) job2() {
	t.service.CronJobResetUserLotteryNumsTask()
}

func (t *TaskServer) job3() {
	t.service.CronJobResetAllPrizePlanTask()
}

func (t *TaskServer) job4() {
	t.service.CronJobFillAllPrizePoolTask()
}
