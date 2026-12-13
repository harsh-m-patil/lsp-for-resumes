const path = require('path');
const vscode = require('vscode');
const { LanguageClient, TransportKind } = require('vscode-languageclient/node');

/** @type {LanguageClient | undefined} */
let client;

/**
 * @param {vscode.ExtensionContext} context
 */
function activate(context) {
  const server =
    process.env.ATS_OPTIMUS_LSP_PATH ||
    path.join(process.env.HOME || '~', '.local', 'bin', 'ats-optimus-prime-lsp');

  client = new LanguageClient(
    'atsOptimusPrime',
    'ATS Optimus Prime',
    {
      command: server,
      transport: TransportKind.stdio,
    },
    {
      documentSelector: [
        { language: 'resume' },
        { language: 'markdown' },
        { language: 'plaintext' },
      ],
    },
  );

  context.subscriptions.push(client.start());
}

function deactivate() {
  if (!client) {
    return undefined;
  }
  return client.stop();
}

module.exports = { activate, deactivate };