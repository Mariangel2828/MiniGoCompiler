grammar MiniGo;

/****** lexer ******/

// keywords
PACKAGE  : 'package';
VAR      : 'var';
TYPE     : 'type';
FUNC     : 'func';
STRUCT   : 'struct';
IF       : 'if';
ELSE     : 'else';
FOR      : 'for';
SWITCH   : 'switch';
CASE     : 'case';
DEFAULT  : 'default';
RETURN   : 'return';
BREAK    : 'break';
CONTINUE : 'continue';
PRINT    : 'print';
PRINTLN  : 'println';
APPEND   : 'append';
LEN      : 'len';
CAP      : 'cap';

// arithmetic
ADD      : '+';
SUB      : '-';
MUL      : '*';
DIV      : '/';
MOD      : '%';

// bitwise
LSHIFT   : '<<';
RSHIFT   : '>>';
BITAND   : '&';
BITOR    : '|';
BITXOR   : '^';
ANDNOT   : '&^';

// comparison
EQEQ     : '==';
NOTEQ    : '!=';
LESS     : '<';
LESSEQ   : '<=';
MORET    : '>';
MOREEQ   : '>=';

// logical
AND      : '&&';
OR       : '||';
NOT      : '!';

// assignment
ASSIGN       : '=';
SHORTDECL    : ':=';
ADDASSIGN    : '+=';
SUBASSIGN    : '-=';
MULASSIGN    : '*=';
DIVASSIGN    : '/=';
MODASSIGN    : '%=';
ANDASSIGN    : '&=';
ORASSIGN     : '|=';
XORASSIGN    : '^=';
LSHIFTASSIGN : '<<=';
RSHIFTASSIGN : '>>=';
ANDNOTASSIGN : '&^=';

// increment / decrement
INC      : '++';
DEC      : '--';

// delimiters
LEFTP    : '(';
RIGHTP   : ')';
LBRACE   : '{';
RBRACE   : '}';
LBRACK   : '[';
RBRACK   : ']';
COMMA    : ',';
SEMI     : ';';
DOT      : '.';
COLON    : ':';

// literals
INTLITERAL    : DIGIT (DIGIT)*;
FLOATLITERAL  : DIGIT+ '.' DIGIT+ ([eE] [+-]? DIGIT+)?
              | DIGIT+ [eE] [+-]? DIGIT+
              ;
RUNELITERAL   : '\'' ( ESC_SEQ | ~['\\\r\n] ) '\'';
RAWSTRINGLITERAL         : '`' .*? '`';
INTERPRETEDSTRINGLITERAL : '"' (ESC_SEQ | ~["\\\r\n])* '"';

IDENTIFIER    : LETTER (LETTER | DIGIT)*;

// comments and whitespace
LINE_COMMENT  : '//' ~[\r\n]* -> skip;
BLOCK_COMMENT : '/*' .*? '*/' -> skip;
WS            : [ \t\r\n]+ -> skip;

fragment ESC_SEQ : '\\' [btnrfv"'\\];
fragment LETTER  : [a-zA-Z_];
fragment DIGIT   : [0-9];


/****** parser ******/

root : PACKAGE IDENTIFIER SEMI topDeclarationList EOF ;

topDeclarationList : (variableDecl | typeDecl | funcDecl)* ;

// ---------- Variable declarations ----------
variableDecl
    : VAR singleVarDecl SEMI                             #singleVariableDecl
    | VAR LEFTP innerVarDecls RIGHTP SEMI                #groupedVariableDecl
    | VAR LEFTP RIGHTP SEMI                              #emptyGroupedVariableDecl
    ;

innerVarDecls : singleVarDecl SEMI (singleVarDecl SEMI)* ;

singleVarDecl
    : identifierList declType ASSIGN expressionList      #typedValueVarDecl     // var x int = 5
    | identifierList ASSIGN expressionList               #inferredVarDecl       // var x = 5
    | singleVarDeclNoExps                                #typedNoValueVarDecl   // var x int
    ;

singleVarDeclNoExps : identifierList declType ;

// ---------- Type declarations ----------
typeDecl
    : TYPE singleTypeDecl SEMI                           #singleTypeDeclaration
    | TYPE LEFTP innerTypeDecls RIGHTP SEMI              #groupedTypeDeclaration
    | TYPE LEFTP RIGHTP SEMI                             #emptyGroupedTypeDeclaration
    ;

innerTypeDecls : singleTypeDecl SEMI (singleTypeDecl SEMI)* ;
singleTypeDecl : IDENTIFIER declType ;

// ---------- Function declarations ----------
funcDecl      : funcFrontDecl block SEMI ;
funcFrontDecl : FUNC IDENTIFIER LEFTP funcArgDecls? RIGHTP declType? ;
funcArgDecls  : singleVarDeclNoExps (COMMA singleVarDeclNoExps)* ;

// ---------- Types ----------
declType
    : LEFTP declType RIGHTP                              #parenDeclType
    | IDENTIFIER                                         #idDeclType
    | sliceDeclType                                      #sliceDeclTypeWrap
    | arrayDeclType                                      #arrayDeclTypeWrap
    | structDeclType                                     #structDeclTypeWrap
    ;

sliceDeclType  : LBRACK RBRACK declType ;
arrayDeclType  : LBRACK INTLITERAL RBRACK declType ;
structDeclType : STRUCT LBRACE structMemDecls? RBRACE ;
structMemDecls : singleVarDeclNoExps SEMI (singleVarDeclNoExps SEMI)* ;

identifierList : IDENTIFIER (COMMA IDENTIFIER)* ;

// ---------- Expressions (Go precedence) ----------
// Listed highest to lowest precedence; ANTLR4 resolves recursion accordingly.
expression
    : (ADD | SUB | NOT | BITXOR) expression                                            #unaryExpression
    | expression (MUL | DIV | MOD | LSHIFT | RSHIFT | BITAND | ANDNOT) expression      #mulExpression
    | expression (ADD | SUB | BITOR | BITXOR) expression                               #addExpression
    | expression (EQEQ | NOTEQ | LESS | LESSEQ | MORET | MOREEQ) expression            #compareExpression
    | expression AND expression                                                        #andExpression
    | expression OR  expression                                                        #orExpression
    | primaryExpression                                                                #primaryExpr
    ;

expressionList : expression (COMMA expression)* ;

primaryExpression
    : operand                                            #operandPrimary
    | primaryExpression selector                         #selectorPrimary
    | primaryExpression index                            #indexPrimary
    | primaryExpression arguments                        #callPrimary
    | appendExpression                                   #appendPrimary
    | lengthExpression                                   #lengthPrimary
    | capExpression                                      #capPrimary
    ;

operand
    : literal                                            #literalOperand
    | IDENTIFIER                                         #idOperand
    | LEFTP expression RIGHTP                            #parenOperand
    ;

literal
    : INTLITERAL                                         #intLiteral
    | FLOATLITERAL                                       #floatLiteral
    | RUNELITERAL                                        #runeLiteral
    | RAWSTRINGLITERAL                                   #rawStringLiteral
    | INTERPRETEDSTRINGLITERAL                           #interpretedStringLiteral
    ;

index     : LBRACK expression RBRACK ;
arguments : LEFTP expressionList? RIGHTP ;   // fixed: original BNF had a grouping ambiguity here
selector  : DOT IDENTIFIER ;

appendExpression : APPEND LEFTP expression COMMA expression RIGHTP ;
lengthExpression : LEN    LEFTP expression RIGHTP ;
capExpression    : CAP    LEFTP expression RIGHTP ;

// ---------- Statements ----------
statementList : statement* ;
block         : LBRACE statementList RBRACE ;

statement
    : PRINT   LEFTP expressionList? RIGHTP SEMI          #printStatement
    | PRINTLN LEFTP expressionList? RIGHTP SEMI          #printlnStatement
    | RETURN expression? SEMI                            #returnStatement
    | BREAK SEMI                                         #breakStatement
    | CONTINUE SEMI                                      #continueStatement
    | simpleStatement SEMI                               #simpleStmtWrap
    | block SEMI                                         #blockStatement
    | switchStmt SEMI                                    #switchStatement
    | ifStatement SEMI                                   #ifStmt
    | loop SEMI                                          #loopStmt
    | typeDecl                                           #typeDeclStmt
    | variableDecl                                       #varDeclStmt
    ;

simpleStatement
    :                                                    #emptySimpleStmt
    | expression                                         #exprSimpleStmt
    | expression INC                                     #incSimpleStmt
    | expression DEC                                     #decSimpleStmt
    | assignmentStatement                                #assignSimpleStmt
    | expressionList SHORTDECL expressionList            #shortDeclStmt
    ;

assignmentStatement
    : expressionList ASSIGN expressionList               #plainAssign
    | expression ADDASSIGN    expression                 #plusAssign
    | expression SUBASSIGN    expression                 #minusAssign
    | expression MULASSIGN    expression                 #starAssign
    | expression DIVASSIGN    expression                 #slashAssign
    | expression MODASSIGN    expression                 #pctAssign
    | expression ANDASSIGN    expression                 #ampAssign
    | expression ORASSIGN     expression                 #pipeAssign
    | expression XORASSIGN    expression                 #caretAssign
    | expression LSHIFTASSIGN expression                 #lshiftAssign
    | expression RSHIFTASSIGN expression                 #rshiftAssign
    | expression ANDNOTASSIGN expression                 #andnotAssign
    ;

ifStatement
    : IF expression block                                                       #ifOnly
    | IF expression block ELSE ifStatement                                      #ifElseIf
    | IF expression block ELSE block                                            #ifElse
    | IF simpleStatement SEMI expression block                                  #ifInit
    | IF simpleStatement SEMI expression block ELSE ifStatement                 #ifInitElseIf
    | IF simpleStatement SEMI expression block ELSE block                       #ifInitElse
    ;

loop
    : FOR block                                                                 #infiniteLoop
    | FOR expression block                                                      #whileLoop
    | FOR simpleStatement SEMI expression SEMI simpleStatement block            #cStyleLoop
    | FOR simpleStatement SEMI SEMI simpleStatement block                       #cStyleLoopNoCond
    ;

switchStmt
    : SWITCH simpleStatement SEMI expression LBRACE expressionCaseClauseList RBRACE   #switchInitExpr
    | SWITCH expression LBRACE expressionCaseClauseList RBRACE                        #switchExpr
    | SWITCH simpleStatement SEMI LBRACE expressionCaseClauseList RBRACE              #switchInit
    | SWITCH LBRACE expressionCaseClauseList RBRACE                                   #switchEmpty
    ;

expressionCaseClauseList : expressionCaseClause* ;
expressionCaseClause     : expressionSwitchCase COLON statementList ;
expressionSwitchCase
    : CASE expressionList                                #caseClause
    | DEFAULT                                            #defaultClause
    ;
