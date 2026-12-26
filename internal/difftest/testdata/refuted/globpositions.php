<?php

declare(strict_types=1);

use Symfony\Component\Finder\Glob;

error_clear_last();

$matches = static fn (string $glob, string $path): bool => preg_match(Glob::toRegex($glob), $path) === 1;

return $matches('/**/[ab]', '/x/y/a')
    && !$matches('/**/[ab]', '/x/y/c')
    && $matches('**/[!a]*/**/b[0-9]', 'x/cd/y/z/b7')
    && !$matches('**/[!a]*/**/b[0-9]', 'x/y/z/b')
    && $matches('a/**', 'a/b/c')
    && $matches('[a][b]', 'ab')
    && substr_count(Glob::toRegex(str_repeat('/**/[a]', 50)), '[a]') === 50
    && error_get_last() === null;
