/**
 * Registration errors.
 */

export class RegistrationError extends Error {
  /**
   * @param {string} message
   */
  constructor(message) {
    super(message);
    this.name = 'RegistrationError';
  }
}
