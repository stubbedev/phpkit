<?php

namespace Symfony\Component\Yaml {
    final class Yaml
    {
        public const PARSE_CONSTANT = 256;
    }

    class Parser
    {
        public function parseFile(string $file, int $flags = 0): mixed
        {
            return $flags === Yaml::PARSE_CONSTANT ? null : false;
        }
    }
}

namespace {
    use Symfony\Component\Config\FileLocator;
    use Symfony\Component\Routing\Loader\YamlFileLoader;
    use Symfony\Component\Yaml\Parser;

    $held = new \ReflectionProperty(YamlFileLoader::class, 'yamlParser');
    if (!$held->isPrivate() || (string) $held->getType() !== Parser::class) {
        return false;
    }

    $file = tempnam(sys_get_temp_dir(), 'routes');
    $loader = new YamlFileLoader(new FileLocator());
    $routes = [$loader->load($file)->count(), $loader->load($file)->count()];
    unlink($file);

    return $routes === [0, 0] && $held->getValue($loader)::class === Parser::class;
}
