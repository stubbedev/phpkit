<?php

return \Symfony\Component\Routing\Generator\UrlGenerator::getRelativePath('/a/b', '/a/') === './';
