<?php
namespace Symfony\Component\DependencyInjection;

abstract class ContainerBuilder implements ContainerInterface
{
    abstract public function register(string $id, ?string $class = null): Definition;
    abstract public function setDefinition(string $id, Definition $definition): Definition;
    abstract public function getDefinition(string $id): Definition;
}
