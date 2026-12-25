<?php

namespace Inspect\FalsyObjects;

final class Feed extends \SimpleXMLElement {}

/** @return list<string> */
function each(string $xml): array
{
    $loaded = simplexml_load_string($xml);
    $told = static function (\SimpleXMLElement|\GMP|null $object): string {
        if ($object) {
            return 'true: ' . $object;
        }

        return $object === null ? 'nothing' : 'false: ' . $object::class;
    };

    return [
        $told(new \SimpleXMLElement('<a/>')),
        $told(new \SimpleXMLElement('<a>1</a>')),
        $told(new Feed('<a/>')),
        $told(gmp_init(0)),
        $told(gmp_init(2)),
        $told(null),
        $told(!$loaded ? null : $loaded),
    ];
}

/** @return list<mixed> */
function empties(string $name): array
{
    $none = new \SimpleXMLElement('<a/>');
    $feed = new Feed('<' . 'a/>');
    $zero = gmp_init(0);
    $date = new \DateTimeImmutable();

    return [!$none, empty($feed), (bool) $zero, $none ?: $name, $feed && $zero, !$date, (bool) $date];
}
