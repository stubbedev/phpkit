<?php

namespace Symfony\Component\DependencyInjection;

interface ContainerInterface extends \Psr\Container\ContainerInterface
{
    public function get(string $id, int $invalidBehavior = 1): ?object;

    public function has(string $id): bool;

    public function getParameter(string $name): mixed;
}
