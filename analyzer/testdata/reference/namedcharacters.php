<?php
namespace NamedCharacters;
function counted(): void { \IntlChar::enumCharNames(1, 4, 'strlen'); }
function typed(): void { \IntlChar::enumCharTypes(strlen(...)); }
function collected(): string
{
    $names = '';
    \IntlChar::enumCharNames(65, 67, static function (int $point, int $choice, string $name) use (&$names): bool { $names .= $name; return true; });
    return $names;
}
