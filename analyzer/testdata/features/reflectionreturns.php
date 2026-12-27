<?php

namespace Features\ReflectionReturns;

use function PHPStan\dumpType;

class Lines extends \ReflectionFunction
{
    /** @return int */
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
class Named extends \ReflectionClass
{
    /** @return array<string, \ReflectionClass<object>> */
    public function getInterfaces(): array
    {
        return parent::getInterfaces();
    }
}

/**
 * @param \ReflectionClass<object> $class
 * @param Named<object> $named
 */
function returned(
    \ReflectionClass $class,
    \ReflectionFunctionAbstract $function,
    \ReflectionMethod $method,
    \ReflectionClassConstant $constant,
    \ReflectionEnumUnitCase $case,
    Lines $lines,
    Named $named,
): void {
    dumpType($class->getInterfaces());
    dumpType($class->getTraits());
    dumpType($class->getStartLine());
    dumpType($class->getEndLine());
    dumpType($function->getStartLine());
    dumpType($method->getEndLine());
    dumpType($constant->getName());
    dumpType($case->getName());
    dumpType($lines->getStartLine());
    dumpType($lines->getEndLine());
    dumpType($named->getInterfaces());
    dumpType($named->getTraits());
}
