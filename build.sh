make clean
make generate
make tidy
make build

# use ANTLR to generate Lexer and Parser code
cd grammars
source generate.sh
cd ..

go build -o golitecc golite/golite.go
