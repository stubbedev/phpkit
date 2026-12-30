<?php

namespace Symfony\Bridge\Twig\Extension;

use Twig\TwigFunction;

final class RoutingExtension
{
    public function getFunctions(): array
    {
        return [new TwigFunction('path', $this->getPath(...)), new TwigFunction('url', $this->getUrl(...))];
    }

    public function getPath(string $name, array $parameters = []): string {}

    public function getUrl(string $name, array $parameters = []): string {}
}
