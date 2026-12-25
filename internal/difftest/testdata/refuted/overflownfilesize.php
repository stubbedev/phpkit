<?php

use Symfony\Component\HttpFoundation\File\UploadedFile;

return is_float((new ReflectionMethod(UploadedFile::class, 'parseFilesize'))->invoke(null, PHP_INT_MAX.'k'));
