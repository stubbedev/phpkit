<?php

namespace Symfony\Component\Routing\Attribute;

#[\Attribute(\Attribute::IS_REPEATABLE | \Attribute::TARGET_CLASS | \Attribute::TARGET_METHOD)]
class Route
{
    public function __construct(public string|array|null $path = null, public ?string $name = null, public array $requirements = []) {}
}
