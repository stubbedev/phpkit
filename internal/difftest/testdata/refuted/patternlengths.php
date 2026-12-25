<?php

use GuzzleHttp\Psr7\Idna;
use Symfony\Component\Finder\Iterator\FilenameFilterIterator;

$written = static function (int $length) use (&$written): \Generator {
    yield '';
    if ($length === 0) {
        return;
    }
    foreach (['/', 'a', 'i', '(', ')', '{', '}', '*', ' ', "\n", '\\', '#'] as $first) {
        foreach ($written($length - 1) as $rest) {
            yield $first . $rest;
        }
    }
};
$filter = new FilenameFilterIterator(new \ArrayIterator([]), [], []);
$isRegex = new \ReflectionMethod($filter, 'isRegex');
$patterns = 0;
foreach ($written(4) as $text) {
    if (!$isRegex->invoke($filter, $text)) {
        continue;
    }
    ++$patterns;
    if (strlen($text) < 3) {
        return false;
    }
}

foreach (['', '%', "\u{e9}", '%C3%A9', "\u{e9}\n", str_repeat("\u{e9}", 1025)] as $host) {
    $short = preg_match('/\A.{1,1024}\z/su', $host) === 1;
    if ($short && $host === '') {
        return false;
    }
}

return $patterns > 0 && Idna::toAscii('') === '';
