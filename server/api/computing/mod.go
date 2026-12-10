package api

// import (
// apiUser "server/api/user"
// apiStorage "server/api/storage"
// )

/*
현재 버전: v1
1. Instance의 메타데이터는 VMName, Image, Tag, Status, ContainerPort, HostPort로 정의한다.
   하지만 Port를 별도로 기입하지 않게되면 노출되지 않도록 하는 것으로 해야 하며, 사용자의 요청으로 노출이 되는 경우에는 String 타입으로 처리한다.
2. Status는 현재 인스턴스의 상태를 나타내며, 예를 들어 Running, Stopped, Pending 등이 될 수 있다.
3. Image는 인스턴스가 사용하는 이미지의 이름을 나타낸다. 하지만 반드시 Tag와 함께 사용될 수 있도록 해야하며,
   가급적 latest 태그를 피하는 것을 권장하도록 안내 문구를 추가해야 한다.
*/
type Instance struct {
	VMName        string
	Image         string
	Tag           string
	Status        string
	ContainerPort string
	HostPort      string
}
