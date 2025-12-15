package main

import (
	"bufio"
	"os"
)

func main() {

	// file, err := os.Open("test.txt")
	// if err != nil{
	//  panic(err)
	//  }
	//  defer file.Close()

	//  data , err := file.Stat()
	//  if err != nil{
	//   panic(err)
	// }
	// fmt.Println("File Name: ", data.Name())
	// fmt.Println("File Size: ", data.Size())

	// // buf := make([]byte, 60)
	// // data1 , err := file.Read(buf)
	// // fmt.Println(data1)
	// // if err != nil{
	// // 	panic(err)
	// // }
	// // for i:=0; i<len(buf); i++{
	// // 	fmt.Println("The data is ", string(buf[i]))
	// // }
	// file, err := os.Open("..")
	// if err != nil{
	// 	panic(err)
	// }
	// defer file.Close()
	// dir , err := file.ReadDir(-1)
	// if err!= nil{
	// 	panic(err)
	// }
	// for _ , fi := range dir{
	// 	fmt.Println("The file name is ", fi.Name())
	// }

	// fileCreation , err := os.Create("newWriteFile.txt")
	// if err != nil{
	// 	panic(err)
	// }
	// defer fileCreation.Close()

	// createString , err := fileCreation.WriteString("Helo this file is create by Moiz")
	// if err != nil{
	// 	panic(err)
	// }
	// fmt.Println("The number of bytes written is ", createString)

	ReadableFile, err := os.Open("test.txt")
	if err != nil {
		panic(err)
	}
	defer ReadableFile.Close()

	CreatableFile, err := os.Create("WritableFile.txt")
	if err != nil {
		panic(err)
	}
	defer CreatableFile.Close()

	reader := bufio.NewReader(ReadableFile)
	writer := bufio.NewWriter(CreatableFile)

	for {
		read1, err := reader.ReadByte()
		if err != nil {
			if err.Error() != "EOF" {
				panic(err)
			}
			break
		}
		writer.WriteByte(read1)
	}

	writer.Flush()

}
