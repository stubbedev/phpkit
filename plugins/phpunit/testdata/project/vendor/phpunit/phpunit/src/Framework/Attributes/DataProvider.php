<?php

namespace PHPUnit\Framework\Attributes;

#[\Attribute(\Attribute::TARGET_METHOD | \Attribute::IS_REPEATABLE)]
final class DataProvider
{
    public function __construct(private string $methodName)
    {
    }
}
