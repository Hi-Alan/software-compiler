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
 * @see castedValue() for a scalar one
 * @see entityId() for an identifier — NEVER castedValue($model, 'id')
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
     * THE SCALAR COUNTERPART OF strings(), AND THE ONE THAT READS THROUGH A CAST
     * ---------------------------------------------------------------------
     * The name says `casted` because that is the whole hazard: on an Eloquent
     * model this goes through `getAttribute()`, which applies the model's
     * declared `$casts` and `$keyType`. For the PRIMARY KEY that means the read
     * is wrong whenever the host stored a string key without declaring
     * `keyType = 'string'` — see entityId() for the full account.
     *
     *   raw attribute 'u_zhang'
     *   castedValue($m, 'id')  '0'    // (int) 'u_zhang' under the default keyType
     *   entityId($m)           'u_zhang'
     *
     * So: this is for FACTS (`roles`, `managed_orgs`, a department code), and
     * entityId() is for IDENTIFIERS. A call of the shape
     * `castedValue($model, 'id')` is the mistake this name exists to make
     * visible — it says out loud that a cast sits between you and the column.
     *
     * WHY THE NAME IS THE FIX AND NOT A THROW
     * ---------------------------------------
     * Rejecting the key name at runtime (throw when `$attribute ===
     * getKeyName()`) looks stronger, and it was rejected on purpose:
     *
     *   - It cannot distinguish the harmful read from a legitimate one. A host
     *     that DID declare `keyType = 'string'` gets the correct value here, so
     *     the guard would break correct code to catch incorrect code.
     *   - It contradicts this class's own doctrine, stated just above: an
     *     unreadable subject answers null precisely so that nothing throws "a
     *     500 in the middle of an authorization check rather than a denial". A
     *     throw on a plausible-looking call replaces a wrong-but-denied answer
     *     with a wrong-and-fatal one.
     *   - And it does not actually stop the mistake, it only moves it: the next
     *     author reaches for entityId() or getKey() instead.
     *
     * The name makes the cast visible at every call site, which is where the
     * decision is made. `CastedValueKeyGuardTest` then makes the rule
     * checkable, because a name nobody reads is not a guard.
     *
     * Null means this subject cannot answer for that attribute, and null is
     * deliberately distinct from '': '' is a value a subject can legitimately
     * hold, while null is the fail-closed "cannot tell" answer. Collapsing the
     * two is what let the id probes stay wrong for so long — see the class
     * docblock.
     *
     * Null is returned instead of a thrown error or a string cast, because
     * Auth::user() may hand back an Illuminate\Auth\GenericUser, which has no
     * __toString. Casting it raised `Error: Object of class ... could not be
     * converted to string` — a 500 in the middle of an authorization check
     * rather than a denial.
     *
     * @see entityId() for an identifier — the only correct way to read a key
     */
    public static function castedValue(mixed $subject, string $attribute): ?string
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
     * The identifier a subject's authorization is keyed by, as a string.
     *
     * THE reason this returns `string` and never `?string` is the SQL boundary,
     * and it is not a style choice. A `?string` handed straight to a query
     * builder is not a stricter filter, it is a different one:
     *
     *   where('subject_id', null)  =>  "subject_id is null"   // MATCHES rows
     *   where('subject_id', '')    =>  "subject_id = ?"       // matches nothing
     *
     * So the null that castedValue() returns as its fail-closed "cannot tell" answer
     * would, at these call sites, turn into `IS NULL` and authorize every row
     * whose subject_id happens to be null — a fail-OPEN. Collapsing null to ''
     * here keeps the deny direction: '' is a value no subject legitimately
     * holds, so the equality test matches zero rows.
     *
     * @see castedValue() for why an unreadable id is null at all
     */
    public static function userId(mixed $user): string
    {
        if (! is_object($user)) {
            // Scalars are already their own id. (string) null is '' and
            // (string) false is '', so the fail-closed answer is reached
            // without a separate branch per scalar type.
            return (string) $user;
        }

        return self::entityId($user) ?? '';
    }

    /**
     * The identifier of a resource-shaped thing: the `id` of a plain object, or
     * the primary key of an Eloquent model.
     *
     * WHY THIS DOES NOT CALL getKey()
     * ---------------------------
     * `getKey()` runs the value through the model's declared `$keyType`, and
     * the default is `'int'`. A model that stores a string primary key but never
     * set `keyType = 'string'` therefore hands back `int(0)` for EVERY row:
     *
     *   raw attribute          'u_zhang'
     *   getKey()               0        // (int) 'u_zhang'
     *   getAttribute('id')     0        // same cast, so castedValue() is no escape
     *
     * Every such resource then keys the authorization matrix by the same "0",
     * so two different resources are indistinguishable to the grant — a
     * cross-subject authorization, not a denial. Note that `castedValue()`
     * cannot serve here either: it reads through getAttribute(), which applies
     * the very same cast. The only correct read is the raw, uncast attribute,
     * which is what the column actually holds.
     *
     * Null means this thing has no readable key, which stays a ?string because
     * every caller here can only answer "cannot tell" with it (see userId() for
     * why that must not become a null at a query boundary).
     */
    public static function entityId(mixed $entity): ?string
    {
        if (! is_object($entity)) {
            return null;
        }

        if ($entity instanceof Model) {
            $raw = $entity->getAttributes()[$entity->getKeyName()] ?? null;

            if ($raw === null) {
                return null;
            }

            return is_scalar($raw) || $raw instanceof Stringable
                ? (string) $raw
                : null;
        }

        // A non-model object may still name its key through getKey() rather
        // than an `id` attribute, so that stays a fallback — but only after
        // `id`, which is what the old property_exists branch preferred.
        //
        // castedValue() rather than a raw read is correct HERE and only here:
        // the Model branch above has already returned, so neither $casts nor
        // $keyType applies to what is left, and the scalar contract is
        // inherited instead of re-derived. Reaching for the raw attribute on
        // this path would duplicate what entityId() exists to centralise.
        $id = self::castedValue($entity, 'id');

        if ($id !== null) {
            return $id;
        }

        if (! method_exists($entity, 'getKey')) {
            return null;
        }

        $key = $entity->getKey();

        return is_scalar($key) || $key instanceof Stringable ? (string) $key : null;
    }

    /**
     * The one place that knows how to read an attribute off a subject.
     *
     * Both strings() and castedValue() go through here so the Eloquent case cannot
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
