<?php

namespace Accepted;

/** @param int<0, 255> $level */
function colours(\GdImage $image, int $any, int $level, \IntlCalendar $calendar, string $number): void
{
    imagecolorallocate($image, 0, 128, 255);
    imagecolorallocate($image, $level, $level, $level);
    imagecolorallocate($image, $level, $any, $level);
    imagecolorallocate($image, 0, 0, 256);
    flock(\STDIN, LOCK_EX | LOCK_NB);
    flock(\STDIN, $any);
    $calendar->get(\IntlCalendar::FIELD_YEAR);
    $calendar->get($any);
    gmp_add(1, '12');
    gmp_add(1, $number);
    if ($any >= 0 && $any <= 255) {
        imagecolorallocate($image, $any, 0, 0);
    }
    try {
        imagecolorallocate($image, $any, 0, 0);
    } catch (\ValueError) {
    }
}

function constructed(string $number, int $scale): \BcMath\Number
{
    new \GMP('12');
    new \GMP($number);
    $one = new \BcMath\Number(1);

    return $one->add(2, 3)->add(2, $scale);
}

function unpacked(string $packed, \stdClass $template, \MessagePack $packer): void
{
    msgpack_unpack($packed, $template);
    $packer->unpack($packed, $template);
}
