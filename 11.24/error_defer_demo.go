package main

import (
	"fmt"
	"os"
)

//fileSize返回给定路径文件的大小（字节），以及可能的错误
//返回值：（int 64，error）
//-正常：返回文件大小，err为nil
//-出错：返回0，err为非nil

func fileSize(path string) (int64, error) {
	//尝试打开文件
	f, err := os.Open(path)
	if err != nil {
		//打开失败，直接把错误返回给调用者
		return 0, err
	}

	//使用defer确保在函数结束前关闭文件
	//无论后面是正常return 还是中途出错，都会执行f.close()
	defer f.Close()

	//获取文件信息
	info, err := f.Stat()
	if err != nil {
		//获取信息失败，同样返回错误
		return 0, err
	}

	//一切正常，返回文件大小和nil错误
	return info.Size(), nil
}

func main() {
	//(1) 先测试一个不存在的文件，观察errror的样子
	size, err := fileSize("not_exist.txt")

	if err != nil {
		fmt.Println("fileSize error (not_exist.txt):", err)
	} else {
		fmt.Println("not_exist.txt size =", size)
	}

	//(2)再测试一个你自己电脑上真实存在的文件
	// 建议改成你目录里真实存在的路径，比如："slice_map_demo.go"
	realFile := "slice_map_demo.go"

	size2, err := fileSize("E:\\Go\\11.24\\slice_map_demo.go")

	if err != nil {
		fmt.Println("fileSize error (", "E:\\Go\\11.24\\slice_map_demo.go", "):", err)
		return
	}
	fmt.Println(realFile, "size =", size2)
}
