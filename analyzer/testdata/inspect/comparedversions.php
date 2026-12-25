<?php

namespace Inspect\ComparedVersions;

function compared(): array
{
    $cut = version_compare("1.0\0b", '1.0');
    $whole = version_compare('1.0b', '1.0');

    return [$cut, $whole];
}
