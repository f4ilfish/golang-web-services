package main

import (
	"fmt"
	"sort"
	"strings"
	"sync"
)

const (
	multiHashCount = 6
	md5HashQuota   = 1
)

func SingleHash(in, out chan interface{}) {
	quotaCh := make(chan struct{}, md5HashQuota)
	wg := &sync.WaitGroup{}
	for dataRaw := range in {
		intData, ok := dataRaw.(int)
		if !ok {
			fmt.Println("can't extract data for single hashing from channel")
		}
		stringData := fmt.Sprintf("%d", intData)
		wg.Add(1)
		go func(data string) {
			defer wg.Done()

			var crcData, crcMd5 string
			wgSub := &sync.WaitGroup{}
			wgSub.Add(2)

			go func() {
				defer wgSub.Done()
				crcData = DataSignerCrc32(data)
			}()

			go func() {
				defer wgSub.Done()
				quotaCh <- struct{}{}
				md5Hash := DataSignerMd5(data)
				<-quotaCh
				crcMd5 = DataSignerCrc32(md5Hash)
			}()

			wgSub.Wait()
			out <- crcData + "~" + crcMd5
		}(stringData)
	}
	wg.Wait()
}

func MultiHash(in, out chan interface{}) {
	wg := &sync.WaitGroup{}
	for dataRaw := range in {
		wg.Add(1)
		stringData, ok := dataRaw.(string)
		if !ok {
			fmt.Println("can't extract data for multi hashing from channel")
		}
		go func(data string) {
			defer wg.Done()

			resultCh := make(chan struct {
				idx   int
				value string
			}, multiHashCount)

			for i := 0; i < multiHashCount; i++ {
				go func(i int) {
					crc := DataSignerCrc32(fmt.Sprintf("%d%s", i, data))
					resultCh <- struct {
						idx   int
						value string
					}{i, crc}
				}(i)
			}

			hashResults := make([]string, multiHashCount)
			for i := 0; i < multiHashCount; i++ {
				r := <-resultCh
				hashResults[r.idx] = r.value
			}
			out <- strings.Join(hashResults, "")
		}(stringData)
	}
	wg.Wait()
}

func CombineResults(in, out chan interface{}) {
	var results []string
	for dataRaw := range in {
		stringData, ok := dataRaw.(string)
		if !ok {
			fmt.Println("can't extract data for combine results from channel")
		}
		results = append(results, stringData)
	}
	sort.Strings(results)
	out <- strings.Join(results, "_")
}

func ExecutePipeline(jobs ...job) {
	wg := &sync.WaitGroup{}
	in := make(chan interface{})
	for _, jb := range jobs {
		wg.Add(1)
		out := make(chan interface{})
		go func(jb job, in, out chan interface{}) {
			defer wg.Done()
			jb(in, out)
			close(out)
		}(jb, in, out)
		in = out
	}
	wg.Wait()
}
