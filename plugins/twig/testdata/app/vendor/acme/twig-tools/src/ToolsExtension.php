<?php

namespace Acme\Tools;

use Twig\Extension\AbstractExtension;
use Twig\TwigFilter;

class ToolsExtension extends AbstractExtension
{
    public function getFilters(): array
    {
        return [
            new TwigFilter('price', [$this, 'price']),
            new TwigFilter('shorten', [self::class, 'shorten']),
        ];
    }

    public function price(int $cents): int
    {
        return $cents;
    }

    public static function shorten(string $text, int $length = 10): string
    {
        return substr($text, 0, $length);
    }
}
