<?php

namespace Symfony\UX\TwigComponent\Twig;

use Twig\Extension\AbstractExtension;
use Twig\TwigFunction;

final class ComponentExtension extends AbstractExtension
{
    public function getFunctions(): array
    {
        return [new TwigFunction('component', [ComponentRuntime::class, 'render'], ['is_safe' => ['all']])];
    }
}
