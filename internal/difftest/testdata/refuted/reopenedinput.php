<?php

use Symfony\Component\Process\InputStream;

$closedWhileRead = new InputStream();
$asked = false;
$closedWhileRead->onEmpty(static function () use (&$asked): void {
    $asked = true;
});
$closedWhileRead->write('b');
$read = [];
foreach ($closedWhileRead as $chunk) {
    $read[] = $chunk;
    $closedWhileRead->close();
}

$closedByItsInput = new InputStream();
$closedByItsInput->write((static function () use ($closedByItsInput): \Generator {
    $closedByItsInput->close();
    yield from [];
})());

return $read === ['b'] && !$asked && iterator_to_array($closedByItsInput, false) === [];
