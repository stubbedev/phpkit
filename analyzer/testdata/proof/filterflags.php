<?php
namespace FilterFlags;
function plain(string $text): mixed { return filter_var($text) ?: filter_var($text, FILTER_VALIDATE_INT, FILTER_FLAG_ALLOW_HEX); }
function optioned(string $text): mixed { return filter_var($text, FILTER_VALIDATE_INT, ['flags' => FILTER_FLAG_ALLOW_HEX, 'options' => ['default' => 1]]); }
/** @param array<string, string> $texts */
function listed(array $texts): mixed { return filter_var_array($texts, FILTER_VALIDATE_INT) ?: filter_var_array($texts, ['a' => FILTER_VALIDATE_INT, 'b' => ['filter' => FILTER_VALIDATE_INT]]); }
function thrown(string $text): mixed { return filter_var($text, FILTER_VALIDATE_INT, FILTER_THROW_ON_FAILURE); }
function thrownJoined(string $text): mixed { return filter_var($text, FILTER_VALIDATE_INT, FILTER_FLAG_ALLOW_HEX | FILTER_THROW_ON_FAILURE); }
function thrownOptioned(string $text): mixed { return filter_var($text, FILTER_VALIDATE_INT, ['flags' => FILTER_THROW_ON_FAILURE]); }
/** @param array<string, mixed> $options */
function thrownUnknown(string $text, int $flags, array $options): mixed { return filter_var($text, FILTER_VALIDATE_INT, $flags) ?: filter_var($text, FILTER_VALIDATE_INT, $options); }
/** @param array<string, string> $texts */
function thrownListed(array $texts): mixed { return filter_var_array($texts, ['a' => ['filter' => FILTER_VALIDATE_INT, 'flags' => FILTER_THROW_ON_FAILURE]]); }
foreach (['plain', 'optioned', 'thrown', 'thrownJoined', 'thrownOptioned'] as $name) {
    try { (__NAMESPACE__ . '\\' . $name)('a'); echo $name, " ok\n"; } catch (\Throwable $e) { echo $name, ' ', $e::class, "\n"; }
}
foreach (['listed', 'thrownListed'] as $name) {
    try { (__NAMESPACE__ . '\\' . $name)(['a' => 'x', 'b' => 'y']); echo $name, " ok\n"; } catch (\Throwable $e) { echo $name, ' ', $e::class, "\n"; }
}
