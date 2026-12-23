<?php

namespace App;

use Nette\Utils\Arrays;
use Nette\Utils\Validators;

function is0(mixed $value): void
{
    if (Validators::is($value, 'int')) {
        $yes = $value;
    } else {
        $no = $value;
    }
}

function asserts0(mixed $value): void
{
    Validators::assert($value, 'int');
    $checked = $value;
}

function is1(mixed $value): void
{
    if (Validators::is($value, 'string')) {
        $yes = $value;
    } else {
        $no = $value;
    }
}

function asserts1(mixed $value): void
{
    Validators::assert($value, 'string');
    $checked = $value;
}

function is2(mixed $value): void
{
    if (Validators::is($value, 'int|string')) {
        $yes = $value;
    } else {
        $no = $value;
    }
}

function asserts2(mixed $value): void
{
    Validators::assert($value, 'int|string');
    $checked = $value;
}

function is3(mixed $value): void
{
    if (Validators::is($value, '?int')) {
        $yes = $value;
    } else {
        $no = $value;
    }
}

function asserts3(mixed $value): void
{
    Validators::assert($value, '?int');
    $checked = $value;
}

function is4(mixed $value): void
{
    if (Validators::is($value, 'numeric')) {
        $yes = $value;
    } else {
        $no = $value;
    }
}

function asserts4(mixed $value): void
{
    Validators::assert($value, 'numeric');
    $checked = $value;
}

function is5(mixed $value): void
{
    if (Validators::is($value, 'numericint')) {
        $yes = $value;
    } else {
        $no = $value;
    }
}

function asserts5(mixed $value): void
{
    Validators::assert($value, 'numericint');
    $checked = $value;
}

function is6(mixed $value): void
{
    if (Validators::is($value, 'list')) {
        $yes = $value;
    } else {
        $no = $value;
    }
}

function asserts6(mixed $value): void
{
    Validators::assert($value, 'list');
    $checked = $value;
}

function is7(mixed $value): void
{
    if (Validators::is($value, 'array')) {
        $yes = $value;
    } else {
        $no = $value;
    }
}

function asserts7(mixed $value): void
{
    Validators::assert($value, 'array');
    $checked = $value;
}

function is8(mixed $value): void
{
    if (Validators::is($value, 'bool')) {
        $yes = $value;
    } else {
        $no = $value;
    }
}

function asserts8(mixed $value): void
{
    Validators::assert($value, 'bool');
    $checked = $value;
}

function is9(mixed $value): void
{
    if (Validators::is($value, 'float')) {
        $yes = $value;
    } else {
        $no = $value;
    }
}

function asserts9(mixed $value): void
{
    Validators::assert($value, 'float');
    $checked = $value;
}

function is10(mixed $value): void
{
    if (Validators::is($value, 'scalar')) {
        $yes = $value;
    } else {
        $no = $value;
    }
}

function asserts10(mixed $value): void
{
    Validators::assert($value, 'scalar');
    $checked = $value;
}

function is11(mixed $value): void
{
    if (Validators::is($value, 'callable')) {
        $yes = $value;
    } else {
        $no = $value;
    }
}

function asserts11(mixed $value): void
{
    Validators::assert($value, 'callable');
    $checked = $value;
}

function is12(mixed $value): void
{
    if (Validators::is($value, 'iterable')) {
        $yes = $value;
    } else {
        $no = $value;
    }
}

function asserts12(mixed $value): void
{
    Validators::assert($value, 'iterable');
    $checked = $value;
}

function is13(mixed $value): void
{
    if (Validators::is($value, 'object')) {
        $yes = $value;
    } else {
        $no = $value;
    }
}

function asserts13(mixed $value): void
{
    Validators::assert($value, 'object');
    $checked = $value;
}

function is14(mixed $value): void
{
    if (Validators::is($value, 'null')) {
        $yes = $value;
    } else {
        $no = $value;
    }
}

function asserts14(mixed $value): void
{
    Validators::assert($value, 'null');
    $checked = $value;
}

function is15(mixed $value): void
{
    if (Validators::is($value, 'unicode')) {
        $yes = $value;
    } else {
        $no = $value;
    }
}

function asserts15(mixed $value): void
{
    Validators::assert($value, 'unicode');
    $checked = $value;
}

function is16(mixed $value): void
{
    if (Validators::is($value, 'email')) {
        $yes = $value;
    } else {
        $no = $value;
    }
}

function asserts16(mixed $value): void
{
    Validators::assert($value, 'email');
    $checked = $value;
}

function is17(mixed $value): void
{
    if (Validators::is($value, 'url')) {
        $yes = $value;
    } else {
        $no = $value;
    }
}

function asserts17(mixed $value): void
{
    Validators::assert($value, 'url');
    $checked = $value;
}

function is18(mixed $value): void
{
    if (Validators::is($value, 'uri')) {
        $yes = $value;
    } else {
        $no = $value;
    }
}

function asserts18(mixed $value): void
{
    Validators::assert($value, 'uri');
    $checked = $value;
}

function is19(mixed $value): void
{
    if (Validators::is($value, 'alnum')) {
        $yes = $value;
    } else {
        $no = $value;
    }
}

function asserts19(mixed $value): void
{
    Validators::assert($value, 'alnum');
    $checked = $value;
}

function is20(mixed $value): void
{
    if (Validators::is($value, 'alpha')) {
        $yes = $value;
    } else {
        $no = $value;
    }
}

function asserts20(mixed $value): void
{
    Validators::assert($value, 'alpha');
    $checked = $value;
}

function is21(mixed $value): void
{
    if (Validators::is($value, 'digit')) {
        $yes = $value;
    } else {
        $no = $value;
    }
}

function asserts21(mixed $value): void
{
    Validators::assert($value, 'digit');
    $checked = $value;
}

function is22(mixed $value): void
{
    if (Validators::is($value, 'lower')) {
        $yes = $value;
    } else {
        $no = $value;
    }
}

function asserts22(mixed $value): void
{
    Validators::assert($value, 'lower');
    $checked = $value;
}

function is23(mixed $value): void
{
    if (Validators::is($value, 'upper')) {
        $yes = $value;
    } else {
        $no = $value;
    }
}

function asserts23(mixed $value): void
{
    Validators::assert($value, 'upper');
    $checked = $value;
}

function is24(mixed $value): void
{
    if (Validators::is($value, 'space')) {
        $yes = $value;
    } else {
        $no = $value;
    }
}

function asserts24(mixed $value): void
{
    Validators::assert($value, 'space');
    $checked = $value;
}

function is25(mixed $value): void
{
    if (Validators::is($value, 'xdigit')) {
        $yes = $value;
    } else {
        $no = $value;
    }
}

function asserts25(mixed $value): void
{
    Validators::assert($value, 'xdigit');
    $checked = $value;
}

function is26(mixed $value): void
{
    if (Validators::is($value, 'identifier')) {
        $yes = $value;
    } else {
        $no = $value;
    }
}

function asserts26(mixed $value): void
{
    Validators::assert($value, 'identifier');
    $checked = $value;
}

function is27(mixed $value): void
{
    if (Validators::is($value, 'class')) {
        $yes = $value;
    } else {
        $no = $value;
    }
}

function asserts27(mixed $value): void
{
    Validators::assert($value, 'class');
    $checked = $value;
}

function is28(mixed $value): void
{
    if (Validators::is($value, 'interface')) {
        $yes = $value;
    } else {
        $no = $value;
    }
}

function asserts28(mixed $value): void
{
    Validators::assert($value, 'interface');
    $checked = $value;
}

function is29(mixed $value): void
{
    if (Validators::is($value, 'type')) {
        $yes = $value;
    } else {
        $no = $value;
    }
}

function asserts29(mixed $value): void
{
    Validators::assert($value, 'type');
    $checked = $value;
}

function is30(mixed $value): void
{
    if (Validators::is($value, 'int:1..')) {
        $yes = $value;
    } else {
        $no = $value;
    }
}

function asserts30(mixed $value): void
{
    Validators::assert($value, 'int:1..');
    $checked = $value;
}

function is31(mixed $value): void
{
    if (Validators::is($value, 'string:1..5')) {
        $yes = $value;
    } else {
        $no = $value;
    }
}

function asserts31(mixed $value): void
{
    Validators::assert($value, 'string:1..5');
    $checked = $value;
}

function is32(mixed $value): void
{
    if (Validators::is($value, 'array:1..')) {
        $yes = $value;
    } else {
        $no = $value;
    }
}

function asserts32(mixed $value): void
{
    Validators::assert($value, 'array:1..');
    $checked = $value;
}

function is33(mixed $value): void
{
    if (Validators::is($value, 'none')) {
        $yes = $value;
    } else {
        $no = $value;
    }
}

function asserts33(mixed $value): void
{
    Validators::assert($value, 'none');
    $checked = $value;
}

function is34(mixed $value): void
{
    if (Validators::is($value, 'number')) {
        $yes = $value;
    } else {
        $no = $value;
    }
}

function asserts34(mixed $value): void
{
    Validators::assert($value, 'number');
    $checked = $value;
}

function is35(mixed $value): void
{
    if (Validators::is($value, 'mixed')) {
        $yes = $value;
    } else {
        $no = $value;
    }
}

function asserts35(mixed $value): void
{
    Validators::assert($value, 'mixed');
    $checked = $value;
}

function is36(mixed $value): void
{
    if (Validators::is($value, 'resource')) {
        $yes = $value;
    } else {
        $no = $value;
    }
}

function asserts36(mixed $value): void
{
    Validators::assert($value, 'resource');
    $checked = $value;
}

function is37(mixed $value): void
{
    if (Validators::is($value, 'App\Mailer')) {
        $yes = $value;
    } else {
        $no = $value;
    }
}

function asserts37(mixed $value): void
{
    Validators::assert($value, 'App\Mailer');
    $checked = $value;
}

function is38(mixed $value): void
{
    if (Validators::is($value, 'int|none')) {
        $yes = $value;
    } else {
        $no = $value;
    }
}

function asserts38(mixed $value): void
{
    Validators::assert($value, 'int|none');
    $checked = $value;
}

function is39(mixed $value): void
{
    if (Validators::is($value, 'pattern:[a-z]+')) {
        $yes = $value;
    } else {
        $no = $value;
    }
}

function asserts39(mixed $value): void
{
    Validators::assert($value, 'pattern:[a-z]+');
    $checked = $value;
}

function is40(mixed $value): void
{
    if (Validators::is($value, 'App\Mailer|string')) {
        $yes = $value;
    } else {
        $no = $value;
    }
}

function asserts40(mixed $value): void
{
    Validators::assert($value, 'App\Mailer|string');
    $checked = $value;
}

function isNumeric(mixed $value): void
{
    if (Validators::isNumeric($value)) {
        $yes = $value;
    } else {
        $no = $value;
    }
}

function isNumericInt(mixed $value): void
{
    if (Validators::isNumericInt($value)) {
        $yes = $value;
    } else {
        $no = $value;
    }
}

function isUnicode(mixed $value): void
{
    if (Validators::isUnicode($value)) {
        $yes = $value;
    } else {
        $no = $value;
    }
}

function isList(mixed $value): void
{
    if (Validators::isList($value)) {
        $yes = $value;
    } else {
        $no = $value;
    }
}

function isNone(mixed $value): void
{
    if (Validators::isNone($value)) {
        $yes = $value;
    } else {
        $no = $value;
    }
}

function isCallable(mixed $value): void
{
    if (Validators::isCallable($value)) {
        $yes = $value;
    } else {
        $no = $value;
    }
}

function isEmail(string $value): void
{
    if (Validators::isEmail($value)) {
        $yes = $value;
    } else {
        $no = $value;
    }
}

function isUrl(string $value): void
{
    if (Validators::isUrl($value)) {
        $yes = $value;
    } else {
        $no = $value;
    }
}

function isUri(string $value): void
{
    if (Validators::isUri($value)) {
        $yes = $value;
    } else {
        $no = $value;
    }
}

function arraysIsList(mixed $value): void
{
    if (Arrays::isList($value)) {
        $yes = $value;
    } else {
        $no = $value;
    }
}

function passing(): void
{
    is16('a@example.com');
    asserts16('a@example.com');
    is17('https://example.com/');
    asserts17('https://example.com/');
    is18('mailto:a@example.com');
    asserts18('mailto:a@example.com');
    is23('ABC');
    asserts23('ABC');
    is24(' ');
    asserts24(' ');
    is27(\ArrayObject::class);
    asserts27(\ArrayObject::class);
    is28(\Countable::class);
    asserts28(\Countable::class);
    is29(\ArrayObject::class);
    asserts29(\ArrayObject::class);
    is36(fopen('php://memory', 'r'));
    asserts36(fopen('php://memory', 'r'));
    is37(new Mailer());
    asserts37(new Mailer());
    isEmail('a@example.com');
    isUrl('https://example.com/');
    isUri('mailto:a@example.com');
}
