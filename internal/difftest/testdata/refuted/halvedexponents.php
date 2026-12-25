<?php

use Brick\Math\Internal\Calculator\NativeCalculator;
use Symfony\Component\Process\Process;

foreach ([2, 3, PHP_INT_MAX, PHP_INT_MIN] as $exponent) {
    if (!is_int(($exponent - $exponent % 2) / 2)) {
        return false;
    }
}

return (string) (new ReflectionMethod(NativeCalculator::class, 'pow'))->getParameters()[1]->getType() === 'int'
    && (new NativeCalculator())->pow('3', 5) === '243'
    && (string) (new ReflectionMethod(Process::class, 'stop'))->getParameters()[0]->getType() === 'float'
    && is_float(microtime(true));
