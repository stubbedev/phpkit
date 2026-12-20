<?php

namespace BuiltinDocs;

final class Token extends \PhpToken
{
}

final class Lexer
{
    /** @return Token[] */
    public function tokenize(string $code): array
    {
        $tokens = Token::tokenize($code);
        $this->postprocess($tokens);

        return $tokens;
    }

    /** @param Token[] $tokens */
    private function postprocess(array $tokens): void
    {
    }
}
