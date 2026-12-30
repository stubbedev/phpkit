<?php

namespace Symfony\UX\TwigComponent\Attribute;

#[\Attribute(\Attribute::TARGET_PROPERTY | \Attribute::TARGET_METHOD)]
final class ExposeInTemplate
{
    public function __construct(public ?string $name = null, public ?string $getter = null, public bool $destruct = false) {}
}
