package main

import (
	"bytes"
	"fmt"
	"github.com/ebitengine/oto/v3"
	"github.com/hajimehoshi/go-mp3"
	"gopkg.in/yaml.v3"
	"io"
	"log"
	"os"
	"time"
)

func main() {
	play()
}

func play() {
	config := GetConfigYaml("./config.yaml")
	// Считывает mp3-файл в память

	fileBytes, err := os.ReadFile(config.Audio)
	if err != nil {
		panic("reading .mp3 failed: " + err.Error())
	}

	// Преобразуйте чистые байты в объект для чтения, который можно использовать с mp3-декодером
	fileBytesReader := bytes.NewReader(fileBytes)

	// Расшифровать файл
	decodedMp3, err := mp3.NewDecoder(fileBytesReader)
	if err != nil {
		panic("mp3.NewDecoder failed: " + err.Error())
	}

	// Подготовьте контекст Oto (для этого будет использоваться ваше аудиоустройство по умолчанию), который будет
	// воспроизводить все наши звуки. Его конфигурация не может быть изменена позже.

	op := &oto.NewContextOptions{}

	// Обычно 44100 или 48000. Другие значения могут привести к искажениям в Oto
	op.SampleRate = 44100

	// Количество каналов (или местоположений), с которых воспроизводятся звуки. Либо 1, либо 2.
	// 1 - монофонический звук, а 2 - стереофонический (большинство динамиков стереофонические).
	op.ChannelCount = 2

	// Формат источника. Формат go-mp3 - это 16-битные целые числа со знаком.
	op.Format = oto.FormatSignedInt16LE

	// Помните, что вы не должны ** создавать более одного контекста
	otoCtx, readyChan, err := oto.NewContext(op)
	if err != nil {
		panic("oto.NewContext failed: " + err.Error())
	}
	// Может потребоваться некоторое время, чтобы аппаратные аудиоустройства были готовы, поэтому мы ждем включения канала.
	<-readyChan

	// Создайте новый "проигрыватель", который будет обрабатывать наш звук. По умолчанию он приостановлен.
	player := otoCtx.NewPlayer(decodedMp3)
	now := time.Now()
	//startTime := time.Date(now.Year(), now.Month(), now.Day(), 9, 00, 0, 0, now.Location())
	stopTime := time.Date(now.Year(), now.Month(), now.Day(), 18, 00, 0, 0, now.Location())
	for {
		currentTime := time.Now()
		if currentTime.After(stopTime) {
			time.Sleep(time.Second * 5)
			break
		}
		fmt.Println("Текущее:", currentTime.Format("2006-01-02 15:04:05"), "сигнал в:", currentTime.Add(time.Duration(config.TimerMinute)*time.Minute).Format("2006-01-02 15:04:05"))
		time.Sleep(time.Minute * time.Duration(config.TimerMinute))
		// Play запускает воспроизведение звука и возвращается, не дожидаясь его завершения (функция Play() является асинхронной).
		player.Play()

		// Мы можем дождаться окончания воспроизведения звука, используя что-то вроде этого
		for player.IsPlaying() {
			time.Sleep(time.Millisecond)
		}
		player.Seek(0, io.SeekStart)
	}
	// Теперь, когда воспроизведение звука завершено, мы можем перезапустить его с самого начала
	//(или перейти в любое место в звуке), используя seek
	//
	//newPos, err := player.Seek(0, io.SeekStart)
	//if err != nil{
	//    panic("player.Seek failed: " + err.Error())
	//}
	//println("Player is now at position:", newPos)
	//player.Play()

	// Если вам больше не нужен проигрыватель / звук, просто закройте
	err = player.Close()
	if err != nil {
		panic("player.Close failed: " + err.Error())
	}
}

type ConfigYaml struct {
	Audio       string `yaml:"audio"`
	TimerMinute int64  `yaml:"timerMinute"`
}

func GetConfigYaml(configPath string) ConfigYaml {
	conf, err := os.ReadFile(configPath)
	if err != nil {
		log.Fatal(fmt.Sprintf("NO FILE %v:", configPath), err)
	}
	var config ConfigYaml

	err = yaml.Unmarshal(conf, &config)
	if err != nil {
		log.Fatal("Failed to unmarshal YAML:", err)
	}

	return config
}
