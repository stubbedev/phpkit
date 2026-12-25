<?php

use Symfony\Component\Finder\Gitignore;

for ($byte = 0; $byte < 256; ++$byte) {
    foreach (['str_starts_with', 'str_ends_with', 'str_contains'] as $holds) {
        if (@$holds(null, chr($byte))) {
            return false;
        }
    }
}

return preg_match(Gitignore::toRegex("*\n!kept/  "), 'dropped') === 1 && preg_match(Gitignore::toRegex("*\n!kept/  "), 'kept/') === 0;
