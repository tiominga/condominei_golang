<!--instalation-->
sudo apt install golang-go
sudo nano ~/.bashrc
export PATH=$PATH:$(go env GOPATH)/bin <!--add in last row, save and exit-->
source ~/.bashrc
mkdir condominei
cd condominei 
go mod init condominei


<!--packages-->
go get github.com/gin-gonic/gin
go get github.com/go-sql-driver/mysql
go get github.com/joho/godotenv
go install -tags 'mysql' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
go get golang.org/x/crypto/bcrypt
go get github.com/gin-contrib/sessions
go install github.com/air-verse/air@latest    <!--Just in dev mod-->
go get github.com/gorilla/csrf
go get github.com/gin-contrib/multitemplate

