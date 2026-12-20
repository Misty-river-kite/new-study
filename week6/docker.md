# Docker
- 模拟完全相同的开发环境，确保程序能够在不同服务器上运行
## Image，Container,Dockerfile,Repository
- Image（镜像）：一个虚拟机的快照，里面包含了要部署的应用程序以及它所关联的所有库（模具）
- Container（容器）：通过镜像可以创建许多container,独立运行，互不影响（模具做的糕点）
- Dickerfile：一个自动化脚本，主要用来创建镜像
- Repository（仓库）：存储和分发镜像的地方，可以包含一个镜像的多个版本
## Docker 基本命令
```
# 拉取镜像（如官方nginx镜像）
docker pull register:仓库地址(官方可以省略)/命名空间(作者名)(官方可以省略)/标签(版本号)(不写就是默认最新版)
//register+空间+名字 = repository(镜像库)
# 运行容器（-d 后台运行，-p 映射端口，就是允许外网访问，和端口号那一部分是一组的）
docker run -d --name 名字 -p 宿主机端口:容器端口 镜像的名字
# 拉取镜像并保存容器
docker run -d --name -p 名字 镜像库:版本
# 查看运行中的容器
docker ps
# 构建镜像（基于当前目录的Dcokerfile）
docker build -t my-app
# 进入容器内部
docker exec -it <容器ID> /bin/bash
```

[Docker官方镜像仓库](https://hub.docker.com)

