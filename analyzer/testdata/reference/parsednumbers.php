<?php
namespace ParsedNumbers;
use function PHPStan\dumpType;
function parsed(\NumberFormatter $format, string $text, int $type): void
{
    dumpType($format->parse($text));
    dumpType($format->parse($text, \NumberFormatter::TYPE_INT32));
    dumpType($format->parse($text, \NumberFormatter::TYPE_DOUBLE));
    dumpType($format->parse($text, $type));
    dumpType(numfmt_parse($format, $text));
    dumpType(numfmt_parse($format, $text, \NumberFormatter::TYPE_INT64));
}
