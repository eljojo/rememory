# ReMemory and Quantum Computers

A ReMemory bundle may wait in a drawer for ten years or more before anyone needs it. Someone could copy it today and keep it, hoping that one day a computer will be strong enough to open it. ReMemory was designed with that day in mind from its [first plan](https://github.com/eljojo/rememory/blob/3c8fa19/rememory-plan.md#L223), long before the news of December 2026.

This page is written in layers. The first section gives the answer. Each one after it goes a step deeper, so you can stop wherever you have what you need. Claims link to sources you can read for yourself.

*Last reviewed: December 2026.*

## The answer

As far as anyone knows today, a quantum computer can't open a ReMemory bundle.

Quantum computers threaten one particular kind of encryption, and your files don't depend on it. Against the kind ReMemory does use, the best known quantum attack is faster guessing, and it isn't nearly fast enough. The pieces you give to people you trust don't depend on how powerful any computer is.

The one exception is the optional time lock. A new attack or a quantum computer could open it before its date, though even then nobody could open your files without enough pieces. If a bundle has a time lock, the README that comes with it says so. See [The time lock](#the-time-lock).

If you've already made bundles, you don't need to replace or remake them.

## The reasoning, step by step

### 1. Quantum computers threaten one kind of encryption

There are two broad kinds of encryption.

**Public-key encryption** lets anyone lock something for you using a key you've published. Websites, messaging apps and many encryption tools depend on it. A large enough quantum computer would break most of it.

> "most traditional public key cryptography (PKC) algorithms in use today will be vulnerable to attack."
> — [UK National Cyber Security Centre](https://www.ncsc.gov.uk/whitepaper/next-steps-preparing-for-post-quantum-cryptography)

**Symmetric encryption** locks and unlocks with the same secret key. Quantum computers barely affect it.

The NSA's December 2026 advisory reflects this. Everything it asks organizations to replace is public-key. Its own post-quantum suite, which it describes as "the suite of post-quantum cryptography (PQC) approved for national security systems", keeps AES, a symmetric cipher, among its core algorithms ([advisory, Table I](https://media.defense.gov/2026/Dec/01/2004039413/-1/-1/0/CSA_Immediate_Actions_Push_Toward_PQC.PDF#page=6)). The NSA asks for 256-bit AES keys in those systems; the UK's National Cyber Security Centre [puts the bar at 128-bit keys](https://www.ncsc.gov.uk/whitepaper/next-steps-preparing-for-post-quantum-cryptography). age, the encryption tool ReMemory uses, always locks files under a 128-bit key, in every mode, including its new post-quantum one ([age source](https://github.com/FiloSottile/age/blob/v1.4.0/age.go#L116)).

Encryption that holds up against quantum computers is called *post-quantum*, or quantum-safe.

### 2. Your files don't depend on public-key encryption

Your files are locked in three layers:

1. They're locked with [age](https://age-encryption.org/), a widely used encryption tool, under a random 128-bit key. (A bit is one yes-or-no choice, and each extra bit doubles the number of possible keys.)
2. That key is locked with a long random password — 256 bits, far too long for anyone to guess.
3. The password is split into pieces, one for each person you chose.

The first two layers are symmetric. The third uses no key at all. age's own guidance says files locked this way need nothing new:

> "Password-encrypted files (age -p) are already post-quantum and require no action."
> — [age](https://age-encryption.org/pq-warning)

### 3. Against symmetric encryption, the best known attack is faster guessing

Without a flaw in the encryption itself, the best a quantum computer is known to do against a symmetric key is guess it, using a method called Grover's algorithm. It speeds guessing up, but the guesses have to happen one after another, and adding more machines helps far less than it does for ordinary guessing. A 128-bit key stays out of reach. NIST [expects AES-128 to remain secure for decades](https://csrc.nist.gov/Projects/post-quantum-cryptography/faqs).

> "AES-128 is safe against quantum computers. SHA-256 is safe against quantum computers. No symmetric key sizes have to change as part of the post-quantum transition."
> — [Filippo Valsorda, Quantum Computers Are Not a Threat to 128-bit Symmetric Keys](https://words.filippo.io/128-bits/)

### 4. The pieces don't depend on computing power

A piece on its own isn't a weaker version of the password. Fewer pieces than the number you chose to require hold no information about it at all, so there's nothing for any computer to work out. This was proven when the method was introduced in 1979 ([Shamir, "How to Share a Secret"](https://dl.acm.org/doi/10.1145/359168.359176)).

### So

A bundle holds one piece and the locked files. Someone holding a copy might try three things, and none of them works:

- attacking public-key encryption, which your files don't depend on;
- guessing the key, which takes far too long;
- working out the password from too few pieces, which reveal nothing about it.

```mermaid
flowchart TD
    F["Your files"] -->|"locked with"| K["File key<br/>128 bits, made by age"]
    K -->|"locked with"| P["Password<br/>256 random bits"]
    P -->|"split into"| S["Pieces<br/>one per person"]

    A["Someone with a<br/>quantum computer"]
    A -->|"breaks public-key encryption"| X1("Nothing to aim at<br/>your files don't depend on it")
    A -->|"guesses the file key"| X2("Far too many guesses<br/>NIST and NCSC consider<br/>128-bit keys enough")
    A -->|"guesses the password"| X3("Even more guesses<br/>each one slow on purpose")
    A -->|"holds a few pieces"| X4("Fewer than enough pieces<br/>reveal nothing about the password")

    X2 -.- K
    X3 -.- P
    X4 -.- S
```

Rectangles are the layers. Rounded boxes are what someone might try, and why it fails.

## Going deeper

### How slow is guessing?

Even with ordinary computers, a 128-bit key is out of reach: it has about 340 trillion trillion trillion possibilities. If every person on Earth ([about 8 billion](https://www.un.org/en/dayof8billion)) had a computer trying a billion keys every second, trying them all would take about 1.3 trillion years, close to a hundred times [the age of the universe](https://wmap.gsfc.nasa.gov/universe/uni_age.html).

A quantum computer can guess faster, but for guessing alone, without finding a flaw in the encryption itself, no quantum computer can beat Grover's algorithm. This was proven in 1997 ([Bennett, Bernstein, Brassard and Vazirani, "Strengths and Weaknesses of Quantum Computing"](https://arxiv.org/abs/quant-ph/9701001)).

Filippo Valsorda, who designed age, works through what that means in practice in [Quantum Computers Are Not a Threat to 128-bit Symmetric Keys](https://words.filippo.io/128-bits/). With generous assumptions about future machines, he estimates that guessing one 128-bit AES key within ten years would take about 140 trillion quantum computers working side by side. He also explains why splitting the work across many machines helps so little.

His numbers are for AES. age uses a different cipher — the method that does the actual locking — called ChaCha20-Poly1305. Its file key is the same size and faces the same kind of search. We know of no separate numbers for age.

### Why do a few pieces reveal nothing?

Picture the password as the point where a straight line meets the left-hand edge of a sheet of graph paper. Each piece is one dot somewhere on that line.

With one dot, the line could tilt any way and meet the edge anywhere, so every password is equally possible. With two dots, there's only one line, and only one answer. When you require more people to agree, ReMemory uses curves that need more dots, but the idea stays the same.

This is why the protection doesn't depend on computers: with too few dots, the answer isn't hidden — it isn't there. Shamir's [original paper](https://dl.acm.org/doi/10.1145/359168.359176) sets this out in two pages. [Wikipedia's article](https://en.wikipedia.org/wiki/Shamir%27s_secret_sharing) walks through it with worked examples.

### Could a smarter attack appear?

Nobody can rule it out. Shamir's method is proven, but none of the ciphers in everyday use is proven unbreakable. The confidence in them comes from decades of the world's cryptographers trying to break them, and failing, and NIST's own reassurance [assumes no new weaknesses are found](https://csrc.nist.gov/Projects/post-quantum-cryptography/faqs).

The December 2026 news shows this kind of surprise can happen: an attack that appears to have been found with the help of AI seems to have weakened a long-studied family of public-key encryption ([below](#the-december-2026-nsa-advisory)). The advisory names no symmetric cipher among those to move away from.

Experts don't all ask for the same margin. The NSA asks for 256-bit keys in national security systems, while NIST and the NCSC accept 128-bit keys. [Appendix D of the security review](security-review.md#appendix-d-post-quantum-posture-december-2026-addendum) explains where ReMemory stands. ReMemory relies on age rather than inventing its own encryption, and would follow age if it changed its approach.

## What encryption can't protect

**Bundles.** Each bundle holds one person's piece. Whoever gathers enough bundles has enough pieces, without breaking anything. Copies left on your computer, in backups or in sent messages deserve the same care as the ones you hand out.

**People.** If enough of the people you chose agree to open it, they can. That's the design. Choose them, and how many must agree, with this in mind.

## The time lock

The optional time lock works differently. A bundle only has one if whoever made it chose to add it, and the README that comes with the bundle says so. The time lock uses [drand](https://drand.love/), a network run by organizations around the world, and it relies on public-key encryption that isn't quantum-safe. Its authors say so directly:

> "neither BLS nor the IBE scheme we are relying on are 'quantum resistant'"
> — [tlock, security considerations](https://github.com/drand/tlock#security-considerations)

The concern isn't only about quantum computers. The December 2026 advisory lists pairing-based cryptography — the maths behind the time lock — among the kinds to move away from, and Filippo Valsorda reads the advisory as describing an attack that needs no quantum computer ([What to Make of the NSA Advisory](https://words.filippo.io/nsa-advisory/)). Nobody has shown the time lock broken, but treat its waiting period as the weakest part of a bundle.

ReMemory places the time lock inside the password layer. Here's what that means:

- **Strangers still can't open your files.** Without enough pieces, they face the same password layer as any other bundle.
- **The waiting period might not hold.** If the time lock is broken, people who bring enough pieces together could open the files before the date you chose.
- **Opening a time-locked bundle needs drand.** If drand stops before the date arrives, the bundle can't be opened at all.

The tlock authors know of no quantum-safe design that could replace theirs ([tlock](https://github.com/drand/tlock#security-considerations)), so there's nothing ReMemory could switch to today. If you use a time lock, choose people you trust to respect the date even if the lock gives way early.

## Recent news

### What does the new age change?

Nothing for ReMemory. The change is to a part of age that ReMemory doesn't use.

age can lock files in two ways: with a public key, or with a password. age added quantum-safe public keys at the end of 2025 ([v1.3.0](https://github.com/FiloSottile/age/releases/tag/v1.3.0)) and made them the default in December 2026 ([v1.4.0](https://github.com/FiloSottile/age/releases/tag/v1.4.0)), when it also began warning about the older keys ([age](https://age-encryption.org/pq-warning)). The password way didn't need to change — it was already safe, as quoted in [step 2](#2-your-files-dont-depend-on-public-key-encryption).

ReMemory has always used the password way. It has moved to age v1.4.0, and bundles are written exactly as before. There are no keys to replace and no bundles to remake. This was first asked in [issue #169](https://github.com/eljojo/rememory/issues/169).

### The December 2026 NSA advisory

In December 2026, the NSA [urged an immediate move to post-quantum cryptography](https://www.nsa.gov/Press-Room/Press-Releases-Statements/Press-Release-View/Article/4662430/nsa-advises-immediate-transition-to-post-quantum-cryptography-to-protect-nation/), warning that "Adversaries are already collecting encrypted information to decrypt once the capabilities become available." It didn't say exactly what was found. Its [advisory](https://media.defense.gov/2026/Dec/01/2004039413/-1/-1/0/CSA_Immediate_Actions_Push_Toward_PQC.PDF) lists kinds of public-key encryption to move away from, including some elliptic curves and the pairing-based cryptography behind the time lock, and names no symmetric cipher. Filippo Valsorda [reads it](https://words.filippo.io/nsa-advisory/) as describing an attack that needs no quantum computer. For ReMemory, it doesn't change the reasoning on this page: your files don't depend on any of the encryption it lists.

## Check it yourself

[Appendix D of the security review](security-review.md#appendix-d-post-quantum-posture-december-2026-addendum) lists every piece of cryptography in ReMemory, with links to the code and a command you can run, and says which parts are affected.
