<?php

namespace PHPUnit\Framework\Attributes;

#[\Attribute(\Attribute::TARGET_METHOD | \Attribute::IS_REPEATABLE)]
final class DataProviderExternal
{
    public function __construct(private string $className, private string $methodName)
    {
    }
}
