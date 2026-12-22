<?php

namespace App\LooseEquality;

const DEBUG = false;
const NAME = 'x';
\define('OTHER', 5);
\define('App\LooseEquality\MORE', getenv('x'));

enum S: string
{
    case A = 'a';
    case B = 'b';
    const D = self::A;
}

class K
{
    const X = 5;
}

function compare(int $i, S $s, string $str, bool $b, ?S $n, float $fl, object $o, S|K $sk): void
{
    if (DEBUG === true) {
        echo 1;
    }
    if (DEBUG == true) {
        echo 1;
    }
    if (NAME === 'y') {
        echo 1;
    }
    if (NAME == 'y') {
        echo 1;
    }
    if (\OTHER == 4) {
        echo 1;
    }
    if (\OTHER === 4) {
        echo 1;
    }
    if (MORE == 4) {
        echo 1;
    }
    if (PHP_INT_MAX === 5) {
        echo 1;
    }
    if (PHP_INT_MAX == 5) {
        echo 1;
    }
    if (PHP_INT_MAX == 9223372036854775807) {
        echo 1;
    }
    if (PHP_INT_MAX > 5) {
        echo 1;
    }
    if (PHP_OS === 'x') {
        echo 1;
    }
    if (PHP_OS == '') {
        echo 1;
    }
    if (PHP_EOL === 'x') {
        echo 1;
    }
    if (DIRECTORY_SEPARATOR === 'x') {
        echo 1;
    }
    if (DIRECTORY_SEPARATOR == '\\') {
        echo 1;
    }
    if (PHP_VERSION_ID === 5) {
        echo 1;
    }
    if (PHP_VERSION_ID >= 80000) {
        echo 1;
    }
    if (PHP_VERSION_ID < 50000) {
        echo 1;
    }
    if (PHP_MAJOR_VERSION === 5) {
        echo 1;
    }
    if (E_ALL === 5) {
        echo 1;
    }
    if (E_ALL == 32767) {
        echo 1;
    }
    if (M_PI == 3) {
        echo 1;
    }
    if (PHP_INT_SIZE === 8) {
        echo 1;
    }
    if (PHP_INT_SIZE === 5) {
        echo 1;
    }
    if (PHP_FLOAT_EPSILON == 5) {
        echo 1;
    }
    if ($s == S::A) {
        echo 1;
    }
    if (S::A == S::B) {
        echo 1;
    }
    if (S::A == S::A) {
        echo 1;
    }
    if ($s == 'a') {
        echo 1;
    }
    if ($s == $str) {
        echo 1;
    }
    if ($s == $b) {
        echo 1;
    }
    if ($s == true) {
        echo 1;
    }
    if ($s == false) {
        echo 1;
    }
    if ($s == null) {
        echo 1;
    }
    if ($n == null) {
        echo 1;
    }
    if ($n == 'a') {
        echo 1;
    }
    if ($s == $o) {
        echo 1;
    }
    if ($s == new K) {
        echo 1;
    }
    if ($s == []) {
        echo 1;
    }
    if ($sk == 1) {
        echo 1;
    }
    if ($s != 'a') {
        echo 1;
    }
    if ($s == $fl) {
        echo 1;
    }
    if ($str == S::A) {
        echo 1;
    }
    if ($i > 5 && $i == 3) {
        echo 1;
    }
    $x = $b ? 1 : 2;
    if ($x == 3) {
        echo 1;
    }
    $y = $b ? 'a' : 'b';
    if ($y == 'c') {
        echo 1;
    }
    $z = $b ? 'a' : '1';
    if ($z == 'c') {
        echo 1;
    }
    $z = $b ? '2' : '1';
    if ($z == '3') {
        echo 1;
    }
    $z = $b ? '2' : '1';
    if ($z == '1.0') {
        echo 1;
    }
    $z = $b ? '2' : '1';
    if ($z == 3) {
        echo 1;
    }
    $z = $b ? '2' : null;
    if ($z == 3) {
        echo 1;
    }
    $z = $b ? 0 : null;
    if ($z == null) {
        echo 1;
    }
    if (K::X == 3) {
        echo 1;
    }
    if (S::D == S::B) {
        echo 1;
    }
}
