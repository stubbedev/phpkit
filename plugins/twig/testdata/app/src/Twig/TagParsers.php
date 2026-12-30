<?php

namespace App\Twig;

use Twig\Token;
use Twig\TokenParser\AbstractTokenParser;

class ExtendsParser extends AbstractTokenParser
{
    public function parse(Token $token)
    {
        $this->parser->getStream()->injectTokens([new Token(Token::NAME_TYPE, 'extends', 1)]);
    }

    public function getTag(): string
    {
        return 'shop_extends';
    }
}

class FromParser extends AbstractTokenParser
{
    public function parse(Token $token)
    {
        $this->parser->addImportedSymbol('function', 'a', 'b');
    }

    public function getTag(): string
    {
        return 'shop_from';
    }
}

class EmbedParser extends AbstractTokenParser
{
    public function parse(Token $token)
    {
        $this->parser->getStream()->injectTokens([new Token(Token::NAME_TYPE, 'extends', 1)]);
        $this->parser->embedTemplate($this->parser->parse($token, $this->ends(...)));
    }

    public function ends(Token $token): bool
    {
        return $token->test('end_shop_embed');
    }

    public function getTag(): string
    {
        return 'shop_embed';
    }
}
