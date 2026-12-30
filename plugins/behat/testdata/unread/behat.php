<?php

use Behat\Config\{Config, Profile, Suite};

$path = getenv('FEATURES');

return (new Config())->withProfile((new Profile('default'))->withSuite((new Suite('a'))->withPaths($path)));
