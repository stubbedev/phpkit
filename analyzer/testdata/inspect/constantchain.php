<?php

namespace ConstantChain;

final class Flags
{
    public const F0 = 1;
    public const F1 = self::F0 << 1;
    public const F2 = self::F1 << 1;
    public const F3 = self::F2 << 1;
    public const F4 = self::F3 << 1;
    public const F5 = self::F4 << 1;
    public const F6 = self::F5 << 1;
    public const F7 = self::F6 << 1;
    public const F8 = self::F7 << 1;
    public const F9 = self::F8 << 1;
    public const F10 = self::F9 << 1;
    public const F11 = self::F10 << 1;
    public const F12 = self::F11 << 1;
    public const F13 = self::F12 << 1;
    public const F14 = self::F13 << 1;
    public const F15 = self::F14 << 1;
    public const F16 = self::F15 << 1;
    public const F17 = self::F16 << 1;
    public const F18 = self::F17 << 1;
    public const F19 = self::F18 << 1;
    public const F20 = self::F19 << 1;
    public const F21 = self::F20 << 1;
    public const F22 = self::F21 << 1;
    public const F23 = self::F22 << 1;
    public const F24 = self::F23 << 1;
    public const F25 = self::F24 << 1;
    public const F26 = self::F25 << 1;
    public const F27 = self::F26 << 1;
    public const F28 = self::F27 << 1;
    public const F29 = self::F28 << 1;
    public const F30 = self::F29 << 1;
    public const F31 = self::F30 << 1;
    public const F32 = self::F31 << 1;
    public const F33 = self::F32 << 1;
    public const F34 = self::F33 << 1;
    public const F35 = self::F34 << 1;
    public const F36 = self::F35 << 1;
    public const F37 = self::F36 << 1;
    public const F38 = self::F37 << 1;
    public const F39 = self::F38 << 1;
    public const ALL = self::F39 | self::F0;
}

function flags(): int
{
    $few = Flags::F3;
    $many = Flags::F39;
    $all = Flags::ALL;

    return $few + $many + $all;
}

flags();
