<?php

namespace Symfony\Bridge\Twig\Extension;

use Twig\TwigFilter;

final class TranslationExtension
{
    public function getFilters(): array
    {
        return [new TwigFilter('trans', $this->trans(...))];
    }

    public function trans(?string $message, array $arguments = [], ?string $domain = null): string {}
}
