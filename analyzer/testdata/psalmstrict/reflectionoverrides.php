<?php

namespace PsalmStrict\ReflectionOverrides;

final class Lines extends \ReflectionFunction
{
    /** @return int */
    #[\Override]
    #[\ReturnTypeWillChange]
    public function getStartLine()
    {
        return 1;
    }
}

/**
 * @template T of object
 * @extends \ReflectionClass<T>
 */
final class Named extends \ReflectionClass
{
    /** @return array<class-string, \ReflectionClass<object>> */
    #[\Override]
    public function getInterfaces(): array
    {
        return parent::getInterfaces();
    }

    /** @return array<trait-string, \ReflectionClass<object>> */
    #[\Override]
    public function getTraits(): array
    {
        return parent::getTraits();
    }
}

final class Names
{
    /** @return non-empty-string */
    public function constant(\ReflectionClassConstant $constant): string
    {
        return $constant->getName();
    }

    /** @return non-empty-string */
    public function kase(\ReflectionEnumUnitCase $case): string
    {
        return $case->getName();
    }
}
