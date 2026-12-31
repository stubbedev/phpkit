<?php

namespace Symfony\Component\DependencyInjection\Loader\Configurator;

class ContainerConfigurator
{
    public function parameters(): static {}

    public function services(): static {}

    public function defaults(): static {}

    public function autowire(): static {}

    public function set(string $id, mixed $value = null): static {}

    public function args(array $arguments): static {}

    public function alias(string $id, string $referencedId): static {}
}

function service(string $serviceId): object {}

function param(string $name): object {}
