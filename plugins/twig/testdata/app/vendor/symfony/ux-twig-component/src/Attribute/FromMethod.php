<?php

namespace Symfony\UX\TwigComponent\Attribute;

final class FromMethod
{
    public function __construct(public readonly string $method) {}
}
