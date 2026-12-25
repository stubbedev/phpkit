<?php

use Symfony\Component\Finder\Glob;

foreach ([false, true] as $flag) {
    if (!is_int(2 + $flag) || !is_int(1 + $flag + 0) || !is_int(5 - $flag) || !is_int(false - $flag)) {
        return false;
    }
}

return Glob::toRegex('**/a', false) === '#^/?(?:[^/]++/)*a$#' && Glob::toRegex('/**', false) === '#^/(?:[^/]++/?)*$#';
