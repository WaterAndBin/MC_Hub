## 开发与测试

### 开发
- go run ./hub/main.go
- go run ./client/main.go

### mc
paper启动mc项目，端口25565

第一次启动服务
- java -Xms1G -Xmx2G -jar paper.jar --nogui
生成eula.txt，将里面的eula设置为true（eula代表接受所生成的协议
）

再一次启动服务
- java -Xms1G -Xmx2G -jar paper.jar --nogui
编辑server.properties，将online-mode设置为false（关正版验证）

