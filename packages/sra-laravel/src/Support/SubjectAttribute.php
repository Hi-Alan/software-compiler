<?php

declare(strict_types=1);

namespace SoftwareCompiler\SraLaravel\Support;

use Illuminate\Database\Eloquent\Model;
use Stringable;
use Traversable;

/**
 * Reads a fact about a subject from the subject object itself.
 *
 * This is the no-hook path: what a host gets when it configures neither
 * AuthzHooks::userRoles nor a RoleGrantSource callback. It is deliberately the
 * same question the documented closures answer (`fn ($user) => $user->roles`),
 * so configuring the hook or relying on the default cannot disagree about who
 * the subject is.
 *
 * Why not `property_exists($user, 'roles')`: that asks whether `roles` is a
 * declared PHP property, which is a different question from "does this subject
 * have roles". An Eloquent model keeps its columns in an internal array and
 * serves them through __get, so `property_exists` is false for every one of them
 * — including a `roles` column listed in $fillable and $casts. Probing for a
 * property therefore reported "this subject has no roles" for subjects that
 * plainly had them, and the field axis then dropped every readable_by field for
 * every reader. Silent, and indistinguishable from a working deny.
 *
 * The same probe guarded the `id` reads that key the authorization matrix, and
 * there it inverted the damage: the guard was false, the code fell through to
 * `(string) $subject`, and Eloquent's __toString handed back the model's whole
 * JSON. The matrix was then keyed by `{"id":1,...}` while the same host's
 * stdClass user keyed it by `1` — so one user, one id, two authorization
 * answers depending only on the subject's class. Hence both shapes live here
 * now, and both go through one reader.
 *
 * @see strings() for a list-valued fact
 * @see value() for a scalar one
 */
final class SubjectAttribute
{
    /**
     * The subject's value for one attribute, as a list of strings.
     *
     * An empty list is the answer for a subject that has none, and for a
     * subject this cannot read one for. That conflates "no roles" with
     * "cannot tell", which is why the caller is documented as fail-closed here
     * and the loud failure belongs at wiring time, not in a response path.
     *
     * @return list<string>
     */
    public static function strings(mixed $subject, string $attribute): array
    {
        $value = self::read($subject, $attribute);

        if ($value instanceof Traversable) {
            $value = iterator_to_array($value);
        }

        if (is_string($value)) {
            $value = [$value];
        }

        if (! is_array($value)) {
            return [];
        }

        $strings = [];
        foreach ($value as $item) {
            // A relation of models would otherwise reach strval() and fatal.
            // Dropping it denies the field, which is the safe direction.
            if (is_scalar($item) || $item instanceof Stringable) {
                $strings[] = (string) $item;
            }
        }

        return $strings;
    }

    /**
     * The subject's value for one attribute, as a single string.
     *
     * The scalar counterpart of strings(). Null means this subject cannot
     * answer for that attribute, and null is deliberately distinct from '':
     * '' is a value a subject can legitimately hold, while null is the
     * fail-closed "cannot tell" answer. Collapsing the two is what let the
     * id probes stay wrong for so long — see the class docblock.
     *
     * Null is returned instead of a thrown error or a string cast, because
     * Auth::user() may hand back an Illuminate\Auth\GenericUser, which has no
     * __toString. Casting it raised `Error: Object of class ... could not be
     * converted to string` — a 500 in the middle of an authorization check
     * rather than a denial.
     */
    public static function value(mixed $subject, string $attribute): ?string
    {
        $value = self::read($subject, $attribute);

        if ($value === null) {
            return null;
        }

        // A subject that holds a list here is not a scalar subject; answering
        // with a joined or json-encoded value would invent an id nobody
        // configured, so this stays null (fail-closed) like an unreadable one.
        if (! is_scalar($value) && ! $value instanceof Stringable) {
            return null;
        }

        return (string) $value;
    }

    /**
     * The one place that knows how to read an attribute off a subject.
     *
     * Both strings() and value() go through here so the Eloquent case cannot
     * be fixed in one and forgotten in the other.
     */
    private static function read(mixed $subject, string $attribute): mixed
    {
        if (! is_object($subject)) {
            return null;
        }

        return $subject instanceof Model
            ? $subject->getAttribute($attribute)
            : ($subject->{$attribute} ?? null);
    }
}
