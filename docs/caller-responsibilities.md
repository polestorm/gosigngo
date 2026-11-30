# What the calling application must do

Status: 2026-11-30, complete for the packages that exist; reviewed again before the first release.

`gosigngo` builds, seals and verifies electronic signatures of records. It does not store anything, does not
authenticate anyone by itself and does not decide who may sign. Part 11 and Annex 11 also ask for things that only
the application, or the organisation that runs it, can do. This page lists them. Each item has an identifier
(`CR-nnn`); [requirements/regulations.md](../requirements/regulations.md) names, for every point of the regulations
about signatures, the library requirements that implement it and the items of this page that complete it. The test
`TestRegulationCoverage` keeps the two files consistent.

An application that uses `gosigngo` is not compliant because of that. It is compliant when it also does what is
listed here and can show it.

| Id | The caller's responsibility | Regulation |
|---|---|---|
| CR-001 | Keep the audit trail. The library reports every signing attempt, successful or not, to the event hook; the application must write these events to a secure, time-stamped audit trail in the same transaction as the change of the record, keep it as long as the record, make it readable and review it. | §11.10(e); Annex 11 9, 12.4 |
| CR-002 | Decide who may sign what. The library calls the policy hook before it signs; the application must implement the hook from its roles and permissions (including rules such as "only a Qualified Person may release a batch") and must also restrict access to the system as a whole. | §11.10(g); Annex 11 15 |
| CR-003 | Control the documentation of the system. The library versions its data format and records every change of it in its changelog; the application must keep its own documentation, including the rule by which it builds the signed content of a record, under revision and change control. | §11.10(k)(2) |
| CR-004 | Give every person one account identifier that never changes and is never given to anyone else, also after the person leaves. The signature stores this identifier, not a login or an e-mail address. | §11.100(a) |
| CR-005 | Verify the identity of a person before giving them an account or any credential used for signing. | §11.100(b) |
| CR-006 | Where FDA rules apply, certify to the agency that the electronic signatures are the legally binding equivalent of handwritten signatures. | §11.100(c) |
| CR-007 | Provide the authentication. The library defines the re-authentication interface and requires it for every signature; the application (for example through `goauthgo`) must implement it with at least two distinct components and report truthfully which components were checked. | §11.200(a)(1) |
| CR-008 | Keep sessions personal: no shared accounts, a session belongs to one person, and the application tells the library truthfully which person owns the session and, if the series mode is switched on, whether the period of controlled access is still continuous. | §11.200(a)(1)(i), (a)(2) |
| CR-009 | Administer credentials and keys so that nobody can sign as someone else alone: passwords are stored only as salted slow hashes, an administrator cannot read or set a password without the owner noticing, and access to the installation key is separated from access to the database. | §11.200(a)(3) |
| CR-010 | If biometric signatures are used, implement them outside the library so that only the owner can use them; the signature records the method by its code. | §11.200(b) |
| CR-011 | Keep each combination of identification code and password unique. | §11.300(a) |
| CR-012 | Check, recall and revise identification codes and passwords periodically (for example password ageing). | §11.300(b) |
| CR-013 | Follow loss management procedures: deauthorise lost, stolen or compromised tokens, cards and devices and issue replacements under control. | §11.300(c) |
| CR-014 | Act on failed attempts. The library reports each one at once with a fixed code; the application must limit repeated attempts (lock-out) and report them urgently to the security unit and, where appropriate, to management. | §11.300(d) |
| CR-015 | Test devices that bear or generate identification codes or passwords (tokens, cards) initially and periodically. | §11.300(e) |
| CR-016 | Establish, in writing, that electronic signatures have the same effect as handwritten ones in the organisation and that people are accountable for what is done under their signature; train the signers. | §11.10(j); Annex 11 14(a) |
| CR-017 | Store the signature as the library returned it, unchanged, in the same transaction as the change of the record's state; lock the signed version (a change is a new version); keep the identifier of the latest signature with the record version, so that a signature removed from the end of the chain is noticed; show the manifestation (name, date and time, meaning) on every display and printout of the signed record. | §11.50(b); §11.70; Annex 11 14(b) |
| CR-018 | Keep the installation key and the key registry: the private key behind `crypto.Signer` (file, HSM or KMS) with restricted access, a copy of the public key registry and the identifier of the first key outside the database (the end of validity and the revocation of a key are not sealed, and only that identifier tells the right registry from a replaced one), the first key introduced by itself and every later key by its predecessor (`seal.Introduce`), key rotation and revocation recorded with time and reason. | §11.70 |
| CR-020 | Build the signed content of a record by a written, versioned rule. The library fixes how a JSON text is canonicalized, not what goes into it: the application decides which fields of the record form the content, records the version of that rule in the signature, and writes values a double cannot hold (identifiers longer than 15 digits, amounts with many digits) as JSON strings, because `jcs` rejects such numbers by default. | §11.70 |
| CR-019 | Provide a correct clock. The library takes the time from the clock the application gives it and records the name of the time source; the application must keep that clock synchronised and protected from change by users. | §11.50(a)(2); Annex 11 14(c) |
