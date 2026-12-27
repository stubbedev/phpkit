<?php

declare(strict_types=1);

namespace CalledBuiltins;

function position(\DirectoryIterator $files): int
{
    $key = $files->key();

    return is_int($key) ? $key : 0;
}

function parts(\IntlBreakIterator $words): \IntlPartsIterator
{
    return $words->getPartsIterator(\IntlPartsIterator::KEY_LEFT);
}

function comment(\Imagick $image): string
{
    $comment = $image->getImageProperty('comment');

    return $comment === false ? 'none' : $comment;
}

function preview(\Imagick $image): \Imagick
{
    return $image->previewImages(\Imagick::PREVIEW_ROTATE);
}

function whiteness(\Imagick $image): float
{
    return $image->getImageWhitePoint()['z'] + $image->getImageRedPrimary()['z'] + $image->getImageGreenPrimary()['z'] + $image->getImageBluePrimary()['z'];
}

/** @return list<float> */
function means(\Imagick $image): array
{
    $means = [];
    foreach ($image->getImageChannelStatistics() as $channel) {
        $means[] = $channel['mean'];
    }

    return $means;
}

function raw(\Imagick $image): string
{
    return $image->identifyImage(true)['rawOutput'] ?? '';
}
