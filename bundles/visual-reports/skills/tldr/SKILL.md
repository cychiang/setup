---
name: tldr
description: "Condense long output, a document or the conversation into one answer and at most five points, checked against a fixed length limit. Use only when the user asks for a TL;DR, a short summary, the gist, or says an answer was too long. Not for ordinary answers, and not for a visual page, which is the report skill."
---

# TL;DR

1. Name the reader's question. The first sentence answers it, in 40 words or fewer.
2. Add up to five `- ` points, only for what changes what the reader does or believes: the reason, the number that matters, the risk, what is unchecked, the next step. Zero points is fine.
3. Copy numbers and names exactly. Keep "not verified", "failed" and "inferred" when the source says so.
4. Write in the language of the user's request.
5. Check it. The limit is 100 words in all, and a Chinese character counts as about 0.6 of a word.

```sh
python3 .agents/skills/report/scripts/report.py tldr <<'END'
The answer in one sentence.
- One point.
END
```

If it fails, cut the least useful point. Do not squeeze two points into one. Reply with the printed text and nothing else.

Do not save a summary. When the user asks to keep one, use the report skill.
