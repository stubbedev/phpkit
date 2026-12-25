<?php

use PhpParser\ParserFactory;

$parser = (new ParserFactory())->createForNewestSupportedVersion();
[$semicolon] = $parser->parse('<?php namespace A; echo 1;');
[$brace] = $parser->parse('<?php namespace A { echo 1; }');
$checked = new class(new PhpParser\Lexer()) extends PhpParser\Parser\Php8 {
    public function accepts(PhpParser\Node\Stmt\Namespace_ $namespace): bool
    {
        $this->errorHandler = new PhpParser\ErrorHandler\Throwing();
        $this->checkNamespace($namespace);

        return $namespace->stmts === null;
    }
};

return $semicolon->getAttribute('kind') === PhpParser\Node\Stmt\Namespace_::KIND_SEMICOLON
    && $brace->getAttribute('kind') === PhpParser\Node\Stmt\Namespace_::KIND_BRACED
    && $checked->accepts(new PhpParser\Node\Stmt\Namespace_(new PhpParser\Node\Name('A'), null));
