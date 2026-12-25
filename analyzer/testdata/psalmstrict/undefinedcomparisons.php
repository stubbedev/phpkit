<?php

echo null !== $style ? strlen('x') : 'none';
echo null !== $style ? strlen('x') : 'none';
echo $style === null ? 'none' : strlen('x');

if (null === $kind) {
    echo strlen('x');
} else {
    echo gettype($kind);
}

if (null === $given) {
    $given = 'x';
}
echo $given;

if (null === $left) {
    return;
}
echo gettype($left);

if ('x' === $text) {
    echo strlen('x');
}
echo gettype($text);

$defined = getenv('HOME');
echo null !== $defined ? 'a' : 'b';
echo gettype($defined);
