<?php

namespace ConstantValueKeys;

final class ImageType
{
    public const JPEG = IMAGETYPE_JPEG;
    public const PNG = 3;
}

final class Image
{
    private const Formats = [ImageType::JPEG => 'jpeg', ImageType::PNG => 'png'];
    private const Global = [IMAGETYPE_GIF => 'gif'];

    /** @return ImageType::* */
    public static function type(string $extension): int
    {
        $types = array_flip(self::Formats);
        if (!isset($types[$extension])) {
            throw new \InvalidArgumentException($extension);
        }
        return $types[$extension];
    }

    public static function dump(): void
    {
        \PHPStan\dumpType(self::Formats);
        \PHPStan\dumpType(self::Global);
    }
}
