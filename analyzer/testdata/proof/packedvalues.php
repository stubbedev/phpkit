<?php
namespace PackedValues;
function unnamed(\stdClass $value): string { return pack('a', $value); }
function counted(\stdClass $value): string { return pack('C', $value); }
function digits(string $digits): string { return pack('H*', $digits); }
function odd(): string { return pack('H4', 'abc'); }
function missing(): string { return pack('id', 1); }
function unused(): string { return pack('C', 1, 2); }
function before(): string { return pack('CX2', 1); }
function endless(): string { return pack('x*'); }
function chosen(string $format): string { return pack($format, 1); }
function huge(float $value): string { return pack('N', $value); }
function hashed(string $text): string { return pack('H*', md5($text)) . pack('H32', md5($text)) . pack('H*', hash('sha256', $text)); }
function headed(int $size, string $text, float $ratio): string { return pack('NnC*', $size, $size, 1, 2, 3) . pack('a8x2C@4X2', $text, $size) . pack('d', $ratio) . pack('H*', 'abcd') . pack('C0'); }
function listed(int $size, \Exception $failure): string { return pack('a*', $failure) . pack('h', $size & 7); }
