<?php

namespace App\Twig;

use App\Order;
use Twig\Attribute\AsTwigFilter;
use Twig\Attribute\AsTwigFunction;
use Twig\Environment;
use Twig\Extension\AbstractExtension;
use Twig\TwigFilter;
use Twig\TwigFunction;
use Twig\TwigTest;

class ShopExtension extends AbstractExtension
{
    public function getFilters(): array
    {
        return [
            new TwigFilter('price', $this->price(...), ['needs_context' => true]),
            new TwigFilter('format_*_number', [$this, 'style']),
            new TwigFilter('intval', static fn (mixed $value): int => (int) $value),
            new TwigFilter('ucwords', 'ucwords'),
            new TwigFilter('spell', $this->spell(...)),
        ];
    }

    public function getFunctions(): array
    {
        return [new TwigFunction('latest_order', [OrderRuntime::class, 'latest']), new TwigFunction('scripts', $this->scripts(...), ['needs_context' => true])];
    }

    public function getTests(): array
    {
        return [new TwigTest('paid', [self::class, 'isPaid'])];
    }

    /** @param array<string, mixed> $context */
    public function price(array $context, int $cents, string $currency = 'EUR'): string
    {
        return $context['locale'] . $cents . $currency;
    }

    public function style(string $style, int|float $number): string
    {
        return $style . $number;
    }

    public static function isPaid(Order $order): bool
    {
        return $order->getTotal() === 0;
    }

    public function spell(int $number, string $inLanguage = 'en'): string
    {
        return $number . $inLanguage;
    }

    /** @return list<string> */
    public function scripts(): array
    {
        return ['app.js'];
    }

    #[AsTwigFilter('initials')]
    public function initials(Environment $twig, string $name): string
    {
        return $twig::class . $name;
    }

    #[AsTwigFunction(name: 'locale', needsCharset: true)]
    public function locale(string $charset): string
    {
        return $charset;
    }
}
