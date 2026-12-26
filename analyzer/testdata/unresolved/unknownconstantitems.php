<?php

namespace Unresolved\UnknownConstantItems;

class Known
{
    const MAP = ['k' => 1];
    const MISSING = self::MAP['z'];
    const UNKNOWN = Absent::MAP['z'];
    const SPREAD = [1, ...Absent::MAP];
    const AFTER = [...Absent::MAP, 'k' => 1];
}

function missing(): int { return Known::MISSING; }
function unknown(): int { return Known::UNKNOWN; }
function spread(): int { return Known::SPREAD; }
function after(): int { return Known::AFTER; }
