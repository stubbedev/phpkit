<?php

namespace ClassExists;

function oneMissingName(): void
{
    $name = 'ClassExists\\Missing';
    if (class_exists($name)) {
        echo $name;
    }
}

/** @param 'ClassExists\\First'|'ClassExists\\Second' $name */
function missingNames(string $name): void
{
    if (class_exists($name)) {
        echo $name;
    }
}
