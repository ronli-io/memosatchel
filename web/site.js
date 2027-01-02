const approve = document.querySelector('#approve');
const lock = document.querySelector('#lock');
const result = document.querySelector('#result');
const rule = document.querySelector('#rule').textContent;

let state = 'pending';
function show(next) {
  state = next;
  const locked = state === 'locked';
  lock.disabled = state !== 'shared' && !locked;
  lock.textContent = locked ? 'Unlock vault' : 'Lock vault';
  approve.disabled = locked;
  approve.textContent = {
    pending: 'Share only the rule',
    shared: 'Revoke access',
    locked: 'Revoke access',
    revoked: 'Reset demo'
  }[state];
  result.textContent = {
    pending: 'Nothing shared yet.',
    shared: rule,
    locked: 'Vault locked. Search is unavailable.',
    revoked: 'Access revoked. Previous results may still be saved.'
  }[state];
}

approve.addEventListener('click', () => {
  show({ pending: 'shared', shared: 'revoked', revoked: 'pending' }[state]);
});
lock.addEventListener('click', () => show(state === 'locked' ? 'shared' : 'locked'));
