package main

import (
	"bufio"
	"fmt"
	"log"
	"math"
	"os"
	"sort"
	"strconv"
	"strings"
)

const INCONSISTENT = "INCONSISTENT"

type Car struct {
	Name             string // 车辆名称
	CatalogPrice     int    // 车辆总价
	PickupCost       int    // 提车价
	CostPerKilometer int    // 单位距离车价
}

type Spy struct {
	Name            string // 间谍名称
	Car             string // 当前用的车辆名称
	Total           int    // 总花费
	NotOnlyOne      bool   // pickup不止一辆车， pickup阶段会产生此错误
	NotPickupReturn bool   // 没有提车就还车，还车阶段会产生此错误
	AccidentOps     bool   // 发生过没有车的事故，事故阶段会产生此错误
}

// 判断当前间谍日志是否异常
func (s *Spy) isInconsistent() bool {
	// 没借就还
	if s.NotPickupReturn {
		return true
	}
	// 借了多辆
	if s.NotOnlyOne {
		return true
	}
	// 没借就故障
	if s.AccidentOps {
		return true
	}
	return false
}

func NewSpy(name string) *Spy {
	return &Spy{
		Name: name,
	}
}

// car name -> Car
var totalCars map[string]*Car  // 记录所有车辆
var totalSpies map[string]*Spy // 记录所有的间谍

func reset(num int) {
	totalCars = make(map[string]*Car, num)
	totalSpies = make(map[string]*Spy, 0)
}

func main() {
	var newReadBuffer = bufio.NewReaderSize(os.Stdin, 1024*1024)
	// test case num
	var num int
	firstLine, _, _ := newReadBuffer.ReadLine()
	num, _ = strconv.Atoi(string(firstLine))
	// test case
	for i := 0; i < num; i++ {
		// 车辆数量，日志数量
		var carNum, logNum int
		numLine, _, _ := newReadBuffer.ReadLine()
		carNum, _ = strconv.Atoi(strings.Split(string(numLine), " ")[0])
		logNum, _ = strconv.Atoi(strings.Split(string(numLine), " ")[1])
		// 每次执行test case之前重置
		reset(carNum)
		// 读取车辆信息
		for m := 0; m < carNum; m++ {
			car := &Car{}
			carLine, _, _ := newReadBuffer.ReadLine()
			car.Name = strings.Split(string(carLine), " ")[0]
			car.CatalogPrice, _ = strconv.Atoi(strings.Split(string(carLine), " ")[1])
			car.PickupCost, _ = strconv.Atoi(strings.Split(string(carLine), " ")[2])
			car.CostPerKilometer, _ = strconv.Atoi(strings.Split(string(carLine), " ")[3])
			totalCars[car.Name] = car
		}
		// 读取日志信息
		for n := 0; n < logNum; n++ {
			var spyName, op, value string
			logLine, _, _ := newReadBuffer.ReadLine()
			spyName = strings.Split(string(logLine), " ")[1]
			op = strings.Split(string(logLine), " ")[2]
			value = strings.Split(string(logLine), " ")[3]
			switch op {
			case "p":
				processPickup(spyName, value)
			case "a":
				percent, _ := strconv.Atoi(value)
				processAccident(spyName, percent)
			case "r":
				distance, _ := strconv.Atoi(value)
				processReturn(spyName, distance)
			default:
				break
			}
		}
		// 输出
		output()
	}
}

// 输出test case 对应的结果
func output() {
	var spyNames []string
	for _, spy := range totalSpies {
		spyNames = append(spyNames, spy.Name)
	}
	sort.Strings(spyNames)
	for _, k := range spyNames {
		spy := totalSpies[k]
		if spy.isInconsistent() || spy.Car != "" || spy.Total == 0 {
			fmt.Printf("%s %s\n", spy.Name, INCONSISTENT)
		} else {
			fmt.Printf("%s %d\n", spy.Name, spy.Total)
		}
	}
}

// spyName 拿到车的间谍, carName 车辆名称
func processPickup(spyName string, carName string) {
	// 判断spy是否存在，如果不存在，添加到totalSpies
	spy, ok := totalSpies[spyName]
	if !ok {
		spy = NewSpy(spyName)
		totalSpies[spyName] = spy
	}
	// spy异常的话直接不再处理
	if spy.isInconsistent() {
		return
	}
	// 判断car是否存在
	car, ok := totalCars[carName]
	if !ok {
		log.Fatalln("pickup car not exists")
	}
	// 判断spy是否已经有车了
	if spy.Car != "" {
		spy.NotOnlyOne = true
		return
	}
	// 提车，还车成功后才会修改Inconsistent
	spy.Car = carName
	spy.Total += car.PickupCost
}

// spyName 间谍还车的时候，车辆行驶的距离
func processReturn(spyName string, distance int) {
	// 判断间谍是否存在
	spy, ok := totalSpies[spyName]
	// 如果间谍不存在，跳过吧
	if !ok {
		spy = NewSpy(spyName)
		totalSpies[spyName] = spy
	}
	// spy异常的话直接不再处理
	if spy.isInconsistent() {
		return
	}
	// 还车前先要有辆车
	if spy.Car == "" {
		spy.NotPickupReturn = true
		return
	}
	// 判断car是否存在，如果Car不存在？？
	car, ok := totalCars[spy.Car]
	if !ok {
		return
	}
	// 计算总消耗
	spy.Total += distance * car.CostPerKilometer
	// -----------------------------------------------------------------------------------------------------
	// 重置间谍的信息
	spy.Car = ""
	spy.NotOnlyOne = false
	spy.NotPickupReturn = false
	spy.AccidentOps = false
}

// 间谍使用车的时候产生的故障
func processAccident(spyName string, percent int) {
	// 判断间谍是否存在
	spy, ok := totalSpies[spyName]
	if !ok {
		// 如果不存在，肯定也没有pickup
		spy = NewSpy(spyName)
		totalSpies[spyName] = spy
		return
	}
	// spy异常的话直接不再处理
	if spy.isInconsistent() {
		return
	}
	// 判断car是否存在，如果Car不存在
	car, ok := totalCars[spy.Car]
	if !ok {
		spy.AccidentOps = true
		return
	}
	spy.Total += int(math.Ceil(float64(car.CatalogPrice*percent) / 100))
}
