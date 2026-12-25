<?php

use Symfony\Component\Console\Input\ArrayInput;
use Symfony\Component\Console\Output\NullOutput;
use Symfony\Component\Console\Style\SymfonyStyle;
use Symfony\Component\String\AbstractUnicodeString;

foreach (['tableZero', 'tableWide'] as $table) {
    if ((new ReflectionProperty(AbstractUnicodeString::class, $table))->hasDefaultValue()) {
        return false;
    }
}

try {
    (new SymfonyStyle(new ArrayInput([]), new NullOutput()))->progressAdvance();
} catch (Symfony\Component\Console\Exception\RuntimeException) {
    return true;
}

return false;
