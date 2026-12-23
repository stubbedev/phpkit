<?php

namespace KeywordClasses;

class Resource
{
    public int $id = 1;
}

/**
 * @param Resource $class
 * @param list<Resource> $listed
 * @param Resource|null $either
 * @param resource $handle
 * @param Number $number
 * @param Boolean $boolean
 */
function kinds($class, $listed, $either, $handle, $number, $boolean): array
{
    return [$class->id, $listed, $either, $handle, $number, $boolean];
}
