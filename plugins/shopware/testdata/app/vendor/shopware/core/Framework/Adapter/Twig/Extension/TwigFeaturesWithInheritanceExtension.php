<?php

namespace Shopware\Core\Framework\Adapter\Twig\Extension;

use Twig\Environment;
use Twig\Node\Expression\AbstractExpression;
use Twig\Node\Expression\BlockReferenceExpression;
use Twig\Node\Node;
use Twig\Parser;
use Twig\TwigFunction;

class TwigFeaturesWithInheritanceExtension
{
    public function getFunctions(): array
    {
        return [
            new TwigFunction('sw_block', null, ['parser_callable' => $this->parseSwBlockFunction(...)]),
            new TwigFunction('sw_source', $this->source(...), ['needs_environment' => true]),
            new TwigFunction('sw_include', $this->include(...), ['needs_environment' => true, 'needs_context' => true]),
        ];
    }

    public function parseSwBlockFunction(Parser $parser, Node $fakeNode, Node $argsNode, int $line): AbstractExpression
    {
        return new BlockReferenceExpression($argsNode, null, $line);
    }

    public function source(Environment $env, string $name, bool $ignoreMissing = false): string
    {
    }

    public function include(Environment $env, array $context, array|string $template, array $variables = [], bool $withContext = true, bool $ignoreMissing = false): string
    {
    }
}
