1、将file_upload和config.yml上传到程序运行之前首先需要修改config.yml配置文件。
2、该配置文件主要包括四个部分，directory代表积压文件存放的目录; ftp_server代表目的端ftp服务器的地址，ftp_port代表ftp服务的端口，ftp_username、ftp_password分别代表目的端ftp服务的用户名和密码。
3、该命令行程序只适用于DTP3.3.1和3.3.2，且积压文件名称为^^1级目录^^2级目录^^3级目录^^文件名.xml格式的文件。
例如积压文件名为^^pass^^20230615^^abc.txt.xml，则此文件代表的意思为需要将abc.txt文件上传到目的端ftp的/pass/20230615/目录下。
4. chmod u+x file_upload，然后./file_upload执行。
