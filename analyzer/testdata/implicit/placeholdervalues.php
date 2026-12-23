<?php
namespace Placeholdervalues;

class Text { public function __toString(): string { return 'text'; } }
/**
 * @param string|false $failed
 * @param int|false $missing
 * @param int|null $absent
 * @param numeric-string $number
 */
function values($failed, $missing, ?int $absent, $number, int $int, float $float, string $text, bool $bool, Text $object, mixed $mixed, $stream): array {
    fprintf($stream, '%d', $text);
    return [
        sprintf('%s', $failed), sprintf('%s', $bool), sprintf('%s', $int), sprintf('%s', $float), sprintf('%s', $absent), sprintf('%s', $object),
        sprintf('%d', $missing), sprintf('%d', $absent), sprintf('%d', $float), sprintf('%d', $text), sprintf('%d', $number), sprintf('%d', '5'), sprintf('%d', $object),
        sprintf('%f', $int), sprintf('%f', $number), sprintf('%f', $text), sprintf('%e', $failed),
        sprintf('%2$s %1$d', $failed, $int), sprintf('%*d', $text, $int), sprintf('%.*f', $int, $float), sprintf('%x', $mixed),
        sprintf($text, $bool), sprintf('%s %d', ...[$text, $failed]),
    ];
}
