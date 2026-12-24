<?php

use Symfony\Component\String\ByteString;
use Symfony\Component\String\CodePointString;
use Symfony\Component\String\UnicodeString;

foreach ([ByteString::class, CodePointString::class, UnicodeString::class] as $class) {
    $text = new $class('abc');
    if (!$text->endsWith(new $class('c')) || !$text->startsWith(new $class('a')) || !$text->equalsTo(new $class('abc'))
        || $text->indexOf(new $class('b')) !== 1 || $text->indexOfLast(new $class('b')) !== 1) {
        return false;
    }
}

return true;
