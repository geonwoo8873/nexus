package api

import "time"

/*
현재 버전: v1
1. Storage의 메타데이터는 FileName, Size, FileType, FilePath로 정의한다.
*/
type Storage struct {
	FileName  string
	FileType  string
	FilePath  string
	Size      string
	CreatedAt time.Time
}
