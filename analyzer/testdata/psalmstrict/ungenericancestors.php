<?php

namespace PsalmStrict\UngenericAncestors;

/** @extends \RecursiveDirectoryIterator<string, \SplFileInfo> */
class Files extends \RecursiveDirectoryIterator
{
}

/** @extends \ArrayIterator<string, \SplFileInfo> */
class Listed extends \ArrayIterator
{
}
