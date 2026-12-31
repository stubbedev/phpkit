<?php

namespace Symfony\Component\Routing\Loader\Configurator;

class RoutingConfigurator
{
    public function import(string|array $resource, ?string $type = null): static {}

    public function collection(string $name = ''): static {}

    public function add(string $name, string|array $path): static {}

    public function alias(string $name, string $alias): static {}

    public function prefix(string|array $prefix): static {}

    public function namePrefix(string $namePrefix): static {}
}
