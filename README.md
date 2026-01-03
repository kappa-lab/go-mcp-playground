# Summary
- GoでMCPサーバーを立ててClaude CLIと接続する

# Quick　start（Connect With ClaudeCLI）
1. server/main.goにMCPサーバーのコードを書く
   1. https://github.com/modelcontextprotocol/go-sdk?tab=readme-ov-file#getting-started
2. `.mcp.json`を作成
   1. 内容はClaudeに質問して作成
3. CaludeCLIを起動
   1. 初回は確認を求められる
4. `greet(name: taro)` を投げる
   1. `{"greeting": "Hi taro"}`がかえる