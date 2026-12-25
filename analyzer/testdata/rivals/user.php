<?php

namespace Rivals;

use function PHPStan\dumpType;

dumpType(STEP);
dumpType(DEFINED);
dumpType(CHOSEN);
dumpType(helper('a', 'b'));
dumpType(shimmed(1));
dumpType(new Database());

echo missing(), MISSING;
