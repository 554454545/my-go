// 演示 defer 用于文件资源释放: 打开成功后紧跟 defer Close(), 防止中途 return 漏关资源
package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
)

func CopyFile(dstFile, srcFile string) (wr int64, err error) {
	src, err := os.Open(srcFile)
	if err != nil {
		return
	}
	defer src.Close()

	dst, err := os.Create(dstFile)
	if err != nil {
		return
	}
	defer dst.Close()

	wr, err = io.Copy(dst, src)
	return wr, err
}

func main() {
	tmpDir := os.TempDir()
	srcPath := filepath.Join(tmpDir, "go_defer_src.txt")
	dstPath := filepath.Join(tmpDir, "go_defer_dst.txt")
	defer os.Remove(srcPath)
	defer os.Remove(dstPath)

	if err := os.WriteFile(srcPath, []byte("hello defer"), 0644); err != nil {
		fmt.Println("write err:", err)
		return
	}

	n, err := CopyFile(dstPath, srcPath)
	fmt.Printf("copied bytes: %d, err: %v\n", n, err)
	// copied bytes: 11, err: <nil>
}
