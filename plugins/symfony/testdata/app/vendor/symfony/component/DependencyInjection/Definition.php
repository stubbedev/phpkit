<?php
namespace Symfony\Component\DependencyInjection;

class Definition
{
    /** @param array<mixed> $arguments */
    public function __construct(?string $class = null, array $arguments = []) {}
    /** @return $this */
    public function setPublic(bool $boolean): static { return $this; }
}
