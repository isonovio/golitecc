#!/bin/bash


alias antlr4='java -Xmx500M -cp "./antlr-4.11.1-complete.jar:$CLASSPATH" org.antlr.v4.Tool'

#Please note this code produces Golang generated code you will need ot change the flag -Dlanguage to your specific language of choice. 
java -Xmx500M -cp "./grammars/antlr-4.11.1-complete.jar:$CLASSPATH" org.antlr.v4.Tool -Dlanguage=Go -no-visitor -package lexer -o ./lexer ./grammars/GoliteLexer.g4
mv ./lexer/grammars/* ./lexer
rmdir ./lexer/grammars
java -Xmx500M -cp "./grammars/antlr-4.11.1-complete.jar:$CLASSPATH" org.antlr.v4.Tool -Dlanguage=Go -no-visitor -package parser -lib ./lexer -o ./parser ./grammars/GoliteParser.g4
mv ./parser/grammars/* ./parser
rmdir ./parser/grammars